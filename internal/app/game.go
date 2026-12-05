// Package app is the Ebitengine game: it runs the emulator once per Update,
// draws it through the CRT renderer, plays the buzzer, and shows the
// library drawer and the settings panel. Game logic lives in chip8; this
// package connects it to the screen, keyboard, touch and speakers.
package app

import (
	"errors"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/rbscholtus/chippie/assets"
	"github.com/rbscholtus/chippie/internal/app/crt"
	"github.com/rbscholtus/chippie/internal/app/input"
	"github.com/rbscholtus/chippie/internal/app/library"
	"github.com/rbscholtus/chippie/internal/app/roms"
	"github.com/rbscholtus/chippie/internal/app/skin"
	"github.com/rbscholtus/chippie/internal/app/sound"
	"github.com/rbscholtus/chippie/internal/catalogue"
	"github.com/rbscholtus/chippie/internal/chip8"
	"github.com/rbscholtus/chippie/internal/platform"
	"github.com/rbscholtus/chippie/internal/romstore"
)

// state is what the TV is doing.
type state uint8

const (
	stateOff      state = iota // waiting for the first click, tap or key
	statePicker                // the library drawer is open; emulation paused
	stateSettings              // the settings panel is open; emulation paused
	stateLoading               // a ROM is tuning in (downloading)
	stateRunning               // emulating
)

// Power-on animation speed: the picture takes 150 updates (2.5 seconds) to
// warm up, like a 1970s "instant-on" set (docs/crt-shader.md).
const powerStep = 1.0 / 150

// startPower is how far the picture must have warmed up before the game
// runs: about a third bright, 1.5 seconds after switching on. Games that
// start at once (e.g. No Internet) would otherwise be lost before they can
// be seen.
const startPower = 0.6

// Switch-off timing, in updates (60 a second). The sweep dies almost at once,
// so the picture collapses in a few frames; the spot of the still-hot cathode
// then fades over about two seconds (docs/crt-shader.md).
const (
	collapseTicks  = 6   // the picture shrinks to the centre
	spotFadeTicks  = 60  // the spot's brightness falls by e every this many
	switchOffTicks = 180 // the end: the spot is gone
)

// Errors shown to the user.
var (
	errUnknownROM      = errors.New("unknown ROM")
	errUnknownPlatform = errors.New("unknown platform")
	errNotPlayable     = errors.New("not playable yet")
)

// Deps are what the game is built from; cmd/chippie wires them up.
type Deps struct {
	Params    platform.Params
	Catalogue *catalogue.Catalogue
	Builtin   *roms.Library // ROMs that need no download
	Store     *romstore.Store
	Prefs     *platform.Prefs
	// CachedROMs, if set, lists the SHA-1s of downloaded ROMs; it may block.
	CachedROMs func() ([]string, error)
	// Refresh, if set, delivers a newer catalogue in the background.
	Refresh <-chan catalogue.RefreshResult
	// Art, if set, reads the TV's images; without it only the picture shows.
	Art ArtFetcher
	// SkinFile, if set, rereads a skin's skin.json from its folder
	// (natively, for F5 while calibrating).
	SkinFile func(dir string) ([]byte, error)
}

// Game is the ebiten.Game.
type Game struct {
	Deps

	machine    *chip8.Machine
	current    library.Entry
	currentROM []byte
	hasROM     bool
	starts     int  // games started (run), for the page status
	paused     bool // the speed knob's bottom stop (setPaused)

	renderer *crt.Renderer
	sound    sound.Output
	picker   *picker
	search   *textField
	settings *settings
	ui       *ui
	tv       *tv
	skins    []skinChoice
	skin     int // index into skins
	osd      *osd
	remote   remote
	grab     *grab // a control being turned

	state        state
	loading      <-chan romstore.Result
	loadingEntry library.Entry
	picked       <-chan platform.PickedFile
	cached       chan []string
	dropped      chan platform.PickedFile
	power        float32 // the power-on animation: 0 cold, 1 warmed up
	tubeOn       bool    // false: the switch-off animation runs or has run
	offLeft      int     // updates left in the switch-off animation
	message      string
	debug        bool
	calibrate    bool
	published    pageStatus // the status last given to the page

	width, height int // layout size in real pixels
	scale         float64

	ptr      pointer
	touchID  ebiten.TouchID
	touching bool
	touchBuf []ebiten.TouchID
}

// New creates the game. A ROM given in the parameters starts loading
// straight away; otherwise the TV waits to be switched on.
func New(d Deps) (*Game, error) {
	mode := crt.ModeCRT
	if d.Params.Shader == platform.ShaderClean {
		mode = crt.ModeClean
	}

	r, err := crt.New(mode)
	if err != nil {
		return nil, fmt.Errorf("create renderer: %w", err)
	}

	u, err := newUI()
	if err != nil {
		return nil, err
	}

	t, skins, skinIdx, o, err := newTVParts(d, r)
	if err != nil {
		return nil, err
	}

	g := &Game{
		Deps:      d,
		machine:   chip8.New(chip8.DefaultProfile(chip8.ModernChip8)),
		renderer:  r,
		picker:    newPicker(library.Build(d.Catalogue, d.Builtin.Offline()), platform.CanPickFiles()),
		search:    newTextField("Search title, author, year or platform"),
		ui:        u,
		tv:        t,
		skins:     skins,
		skin:      skinIdx,
		osd:       o,
		debug:     d.Params.Debug,
		calibrate: d.Params.Calibrate,
		scale:     1,
		ptr:       pointer{threshold: dragThreshold},
		dropped:   make(chan platform.PickedFile, 1),
		cached:    make(chan []string, 1),
	}
	g.renderer.Update(g.machine.Display())
	g.loadVolume()
	g.ui.touch = platform.TouchScreen() // the remote shows from the start on phones
	g.loadLibraryFamily()

	if d.CachedROMs != nil {
		go func() {
			keys, _ := d.CachedROMs() // no list just means no "offline" marks yet
			g.cached <- keys
		}()
	}

	if d.Params.ROM != "" {
		g.power = 1
		g.tubeOn = true
		g.renderer.SetPower(1)

		if err := g.startROM(d.Params.ROM); err != nil {
			g.message = err.Error()
			g.state = statePicker
		}
	}

	return g, nil
}

// skinChoice is one TV skin the user can pick.
type skinChoice struct {
	dir  string // its folder, under tv/
	skin *skin.Skin
}

// skinPrefKey is where the chosen skin's folder is saved.
const skinPrefKey = "skin"

// loadSkins parses every embedded skin, the default first.
func loadSkins() ([]skinChoice, error) {
	files, err := assets.Skins()
	if err != nil {
		return nil, err //nolint:wrapcheck // says what failed
	}

	out := make([]skinChoice, 0, len(files))

	for _, f := range files {
		sk, err := skin.Parse(f.JSON)
		if err != nil {
			return nil, fmt.Errorf("TV skin %s: %w", f.Dir, err)
		}

		out = append(out, skinChoice{dir: f.Dir, skin: sk})
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("TV skins: %w", skin.ErrInvalid)
	}

	return out, nil
}

// savedSkin is the index of the skin saved in prefs, or the default's.
func savedSkin(skins []skinChoice, prefs *platform.Prefs) int {
	if dir, ok := prefs.Get(skinPrefKey); ok {
		for i, s := range skins {
			if s.dir == dir {
				return i
			}
		}
	}

	return 0
}

// newTVParts builds the TV with the saved skin, and its on-screen display.
func newTVParts(d Deps, r *crt.Renderer) (*tv, []skinChoice, int, *osd, error) {
	skins, err := loadSkins()
	if err != nil {
		return nil, nil, 0, nil, err
	}

	o, err := newOSD(r)
	if err != nil {
		return nil, nil, 0, nil, fmt.Errorf("OSD font: %w", err)
	}

	i := savedSkin(skins, d.Prefs)

	return newTV(skins[i].skin, skins[i].dir, d.Art), skins, i, o, nil
}

// Update runs one 60 Hz tick: input, background results, then at most one
// emulated frame.
func (g *Game) Update() error {
	in := g.readPointer()
	if in.touch && !g.ui.touch {
		g.ui.touch = true // bigger rows and touch wording from now on
		g.search.blur()   // on touch, the keyboard opens only when asked
		g.relayout()
	}

	gesture := in.pressed || len(inpututil.AppendJustPressedKeys(nil)) > 0
	if gesture && !g.sound.Started() {
		if err := g.sound.Start(); err != nil {
			g.message = err.Error()
		}
	}

	g.functionKeys()
	g.pollBackground()
	g.checkDrops()

	if g.tv.update() {
		g.publishLayout() // the controls work now
	}

	g.remote.update()

	wasOff := g.state == stateOff
	if g.updateControls(in) {
		in = pointerInput{touch: in.touch, pos: in.pos} // a control used it
	}

	var err error

	switch g.state {
	case stateOff:
		if gesture && wasOff {
			g.switchOnAt(in)
			g.ptr.release(in.pos) // this press switched on; it doesn't pick
		}
	case statePicker:
		err = g.updatePicker(in)
	case stateSettings:
		g.updateSettings(in)
	case stateLoading:
		g.renderer.Static(uint64(ebiten.Tick())) //nolint:gosec // G115: Tick is never negative
	case stateRunning:
		g.updateRunning(in)
	}

	// The search field exists only in the picker. However the picker is
	// left (a game starts, settings open, the TV switches off), the field
	// loses the focus, so the phone's keyboard and the keyboard box go too.
	if g.state != statePicker && g.search.focused {
		g.search.blur()
	}

	g.animatePower()
	g.tv.controls.on = g.state != stateOff
	g.osd.update()

	if g.status() != g.published {
		g.publishLayout()
	}

	return err
}

// shouldRun reports whether the emulator runs this tick: only while a ROM
// runs, the picture has warmed up enough to be seen (power, startPower),
// the app is in front (platform.InFront) and the machine hasn't halted.
func shouldRun(s state, power float32, inFront, halted bool) bool {
	return s == stateRunning && power >= startPower && inFront && !halted
}

// Layout returns the real pixel size (outside size × device scale), so the
// picture is sharp on high-density screens.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.scale = ebiten.Monitor().DeviceScaleFactor()
	w := int(float64(outsideWidth) * g.scale)
	h := int(float64(outsideHeight) * g.scale)

	if w != g.width || h != g.height {
		g.width, g.height = w, h
		g.relayout()
	}

	return w, h
}

// Draw draws the picture, the TV around it, the remote, then any overlay.
func (g *Game) Draw(screen *ebiten.Image) {
	c := g.tv.skin.Colour()
	screen.Fill(color.RGBA{R: c[0], G: c[1], B: c[2], A: 0xFF})
	g.tv.drawBackdrop(screen)
	g.renderer.Draw(screen, uint64(ebiten.Tick())) //nolint:gosec // G115: Tick is never negative
	g.tv.draw(screen)
	g.remote.draw(screen, g.ui.face, g.keysHint())
	g.ui.draw(screen, g)

	if g.calibrate {
		g.tv.drawCalibration(screen, g.minHit())
	}
}

// keysHint is the keys the remote lights up for the running game, a bit
// per hex key (remoteLit).
func (g *Game) keysHint() uint16 {
	read, _ := g.machine.KeysRead()

	return remoteLit(g.current.Keys, read)
}

// remoteLit chooses the keys the remote lights: the database's keys hint,
// if the game has one, and the other keys the game has checked so far (read,
// from Machine.KeysRead, as input.AlsoRead filters them), which fill in as
// it plays. A game that only waits for any key reads none.
func remoteLit(hints map[string]int, read uint16) uint16 {
	hint := input.HintMask(hints)

	return hint | input.AlsoRead(hint, read)
}
