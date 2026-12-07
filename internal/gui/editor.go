// Package gui is the editor's window content: a MyGo native view that draws
// the Neovim cell grid and feeds keyboard and input-method events back.
//
// The grid model (package grid) and the key translation (package input) are
// kept apart from this package, which only draws and wires them.
package gui

import (
	"sync"
	"sync/atomic"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/r404r/mygonvim/internal/fluent"
	"github.com/r404r/mygonvim/internal/fontcfg"
	"github.com/r404r/mygonvim/internal/grid"
	"github.com/r404r/mygonvim/internal/input"
	"github.com/r404r/mygonvim/internal/winlayout"
)

// Backend is what the editor needs of Neovim. Its methods must not block: the
// UI thread calls them (nvimproc.Session queues the calls).
type Backend interface {
	Input(keys string)
	Resize(cols, rows int)
	Command(cmd string)
	// Mouse is nvim_input_mouse: see nvimproc.Session.Mouse.
	Mouse(button, action, modifier string, row, col int)
	Paste(text string)
	Copy()
	Cut()
}

// Config is the editor's look.
type Config struct {
	// Chrome is non-nil only for a Windows 11 editor window.
	Chrome *fluent.TitleBar
	// FontFamily is a family list as ui.Font takes it, e.g. "Menlo, monospace".
	// It is what the -font flag gave, "" for none. Neovim's guifont option and
	// the font saved from the menu come before it (see fontcfg.Resolve).
	FontFamily string
	// FontSize is in DIPs, 0 for the default.
	FontSize float32
	// SavedFont is the font chosen in the menu earlier, if any.
	SavedFont fontcfg.Choice
	// Cols and Rows size the blank model before the first frame measures the
	// window. That frame always reports its grid to the backend.
	Cols, Rows int
}

// Hooks are called from the redraw goroutine as updates arrive; any may be nil.
type Hooks struct {
	// Invalidate asks the window for a new frame: Window.Invalidate.
	Invalidate func()
	// SetTitle sets the window title: Window.SetTitle.
	SetTitle func(title string)
	// FontChanged is called on the main thread when the editor starts to
	// draw with another font, whoever asked for it.
	FontChanged func(fontcfg.Choice)
	// SaveFont stores the font chosen in the menu, to start with next time. A
	// failure is the hook's to report.
	SaveFont func(fontcfg.Choice)
	// PasteClipboard queues a native read and paste without blocking the UI.
	PasteClipboard func()
	// ApplyAppearance follows Neovim's background option on the main thread.
	ApplyAppearance func(background string)
}

// Editor is the view of one Neovim. Create it with NewEditor, give View to the
// window, and let OnRedraw receive the session's redraw notifications.
type Editor struct {
	Model   *grid.Model
	be      Backend
	tr      *input.Translator
	wheel   *input.Wheel
	pointer input.Pointer
	cfg     Config
	hooks   Hooks
	layout  atomic.Pointer[winlayout.Snapshot]

	// The font sources: the -font flag and the defaults never change; the
	// 'guifont' option arrives on Neovim's goroutine, under fontMu. Neovim's
	// own default for 'guifont' is not a choice (see SetDefaultGuiFont).
	flag, def  fontcfg.Choice
	fontMu     sync.Mutex
	guiRaw     string         // 'guifont' as Neovim last said
	guiDefault string         // 'guifont' as Neovim has it before any config
	guiKnown   bool           // guiDefault was set: until then 'guifont' is not used
	guiFont    fontcfg.Choice // guiRaw, parsed; zero when it is the default
	fontDirty  bool

	// Main thread only, below.
	saved             fontcfg.Choice // the menu's choice
	cur               fontcfg.Choice // what fonts were built from
	fonts             [4]ui.Font     // by bold | italic<<1
	metricsFor        float32        // the scale cw, ch and base were measured at; 0 before the first
	cw, ch            float32        // a cell, in DIPs, a whole number of pixels each way
	base              float32        // the baseline's distance below a cell's top
	asc, desc         float32
	reqCols           int // the grid last asked of Neovim
	reqRows           int
	focused           bool
	paintCount        atomic.Uint64 // times draw has run; tests require a painted frame
	paintScheduled    atomic.Bool
	uiMu              sync.Mutex
	post              func(func())
	gridEl            ui.Element
	cursorSig         *ui.Signal[mygostyle.CursorShape]
	shaped            map[shapeKey][]ui.Glyph
	scratch           []ui.Glyph
	txt               []byte
	cols              []int
	hoverX, hoverY    float32
	hoverKnown        bool
	hoverHeld         bool
	hoverCursor       mygostyle.CursorShape
	backgroundVersion uint64
}

type shapeKey struct {
	text  string
	style uint8 // bold | italic<<1
}

// NewEditor makes an editor whose model is a blank cfg.Cols x cfg.Rows grid.
func NewEditor(be Backend, cfg Config, hooks Hooks) *Editor {
	if cfg.Cols < 1 || cfg.Rows < 1 {
		cfg.Cols, cfg.Rows = 80, 24
	}
	e := &Editor{
		Model: grid.New(cfg.Cols, cfg.Rows), be: be, tr: input.New(), wheel: input.NewWheel(), cfg: cfg, hooks: hooks,
		shaped:      map[shapeKey][]ui.Glyph{},
		cursorSig:   ui.NewSignal(mygostyle.CursorDefault),
		hoverCursor: mygostyle.CursorDefault,
		flag:        fontcfg.Choice{Family: cfg.FontFamily, Size: max(cfg.FontSize, 0)},
		def:         fontcfg.Choice{Family: DefaultFontFamily, Size: 14},
		saved:       cfg.SavedFont,
	}
	e.refreshFontQuietly()
	return e
}

// OnRedraw applies a "redraw" notification to the model and asks for a frame
// when it ended a batch (flush). It runs on the Neovim client's goroutine.
func (e *Editor) OnRedraw(updates ...[]any) {
	res := e.Model.Apply(updates...)
	if res.TitleChanged && e.hooks.SetTitle != nil {
		var t string
		e.Model.Read(func(s *grid.State) { t = s.Title })
		e.hooks.SetTitle(t)
	}
	if res.GuiFontChanged {
		// The font changes on the main thread, at the start of a frame.
		var v string
		e.Model.Read(func(s *grid.State) { v = s.GuiFont })
		e.setGuiFont(v)
	}
	if res.Flushed || res.GuiFontChanged || res.BackgroundChanged {
		e.requestGridPaint()
	}
}

// View builds the editor's element: one focusable box that draws the grid, takes
// every key, and tells the system where the cursor is for input methods.
func (e *Editor) View() {
	c := ui.Current()
	post := c.Post
	e.uiMu.Lock()
	e.post = post
	e.uiMu.Unlock()
	if e.cfg.Chrome != nil {
		e.cfg.Chrome.OnMenuClosed = func() {
			e.uiMu.Lock()
			el := e.gridEl
			e.uiMu.Unlock()
			if el.Valid() {
				el.Focus()
			}
		}
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Children(func() {
			e.cfg.Chrome.View()
			e.content()
		})
	} else {
		e.content()
	}
	// A background that arrived before this view existed could not post a
	// frame. Apply it once the view is up, on the first frame, as before.
	post(func() { e.syncChrome() })
}

func (e *Editor) content() {
	el := ui.Box().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Height(mygostyle.Fill),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Cursor(e.cursorSig),
	).Focusable().FocusRing(false).AutoFocus().Label("Neovim")
	e.uiMu.Lock()
	el.Ref(&e.gridEl)
	e.uiMu.Unlock()
	el.OnKey(e.onKey).OnKeyUp(e.onKeyUp).OnPointer(func(ev ui.PointerEvent) { e.point(ev) }).OnPointerMove(func(x, y float32) { e.hoverMove(x, y) }).OnScroll(e.onScroll)
	el.TextInputClient(e)
	el.Draw(e.draw)
	ui.Effect(func() {
		// 1.0's Focused is the element only, and a window blur leaves it
		// set. Read the window first, then &&, so the solid cursor clears.
		active := ui.Current().WindowActive().Get()
		e.focused = active && el.Focused()
		el.Repaint()
	})
}

// onKey is the grid's OnKey. Alt by itself is the title bar's when there is
// one, and Ctrl+Shift+C/V are the Edit menu's copy and paste.
func (e *Editor) onKey(ev ui.KeyEvent) bool {
	if e.cfg.Chrome != nil {
		if ev.Key == ui.KeyUnknown && (ev.Code == ui.CodeAltLeft || ev.Code == ui.CodeAltRight) && ev.Mods&(ui.Ctrl|ui.Super) == 0 {
			return true
		}
		if ev.Mods == ui.Ctrl|ui.Shift {
			switch ev.Key {
			case ui.KeyC:
				return e.EditCommand("copy")
			case ui.KeyV:
				return e.EditCommand("paste")
			}
		}
	}
	keys, taken := e.tr.KeyDown(ev)
	if keys != "" {
		e.be.Input(keys)
	}
	return taken
}

func (e *Editor) onKeyUp(ev ui.KeyEvent) bool {
	if e.cfg.Chrome != nil && ev.Key == ui.KeyUnknown &&
		(ev.Code == ui.CodeAltLeft || ev.Code == ui.CodeAltRight) && ev.Mods&(ui.Ctrl|ui.Super) == 0 {
		return true
	}
	return e.tr.KeyUp(ev)
}

// EditCommand handles native Edit menu commands on the main thread.
func (e *Editor) EditCommand(command string) bool {
	switch command {
	case "paste":
		if e.hooks.PasteClipboard != nil {
			e.hooks.PasteClipboard()
		}
	case "undo":
		e.be.Input("<Cmd>undo<CR>")
	case "redo":
		e.be.Input("<Cmd>redo<CR>")
	case "selectAll":
		e.be.Input("<C-\\><C-n>ggVG")
	case "copy":
		e.be.Copy()
	case "cut":
		e.be.Cut()
	default:
		return false
	}
	return true
}

// point shares the wheel's clamped cell mapping and mouse_off state. Pointer
// follows MyGo's single captured press, releasing it before a new press. Calls
// stay ordered in the backend queue; before cell metrics are known it takes
// nothing, as scroll does. The bool is whether the gesture is the editor's.
func (e *Editor) point(ev ui.PointerEvent) bool {
	if e.cw <= 0 || e.ch <= 0 {
		return false
	}
	e.hoverX, e.hoverY, e.hoverKnown = ev.X, ev.Y, true
	switch ev.Kind {
	case ui.PointerPress:
		e.hoverHeld = true
		e.publishCursor(e.pointerCursor())
	case ui.PointerRelease, ui.PointerCancel:
		e.hoverHeld = false
		e.hoverMove(ev.X, ev.Y)
	}
	cols, rows := e.Model.Size()
	row, col := input.CellAt(ev.X, ev.Y, e.cw, e.ch, cols, rows)
	var off bool
	e.Model.Read(func(s *grid.State) { off = s.MouseOff })
	events, taken := e.pointer.Handle(ev, row, col, !off)
	for _, m := range events {
		e.be.Mouse(m.Button, m.Action, m.Modifier, m.Row, m.Col)
	}
	return taken
}

// hoverMove records an unpressed pointer and reports whether its cursor changed.
func (e *Editor) hoverMove(x, y float32) bool {
	e.hoverX, e.hoverY, e.hoverKnown = x, y, true
	if e.hoverHeld {
		return false
	}
	next := e.pointerCursor()
	changed := next != e.hoverCursor
	e.publishCursor(next)
	return changed
}

// PointerCursor is the text client's cursor for an unpressed move. Zero is
// CursorDefault, which leaves the styled cursor in place.
func (e *Editor) PointerCursor(x, y float32) mygostyle.CursorShape {
	if e.hoverHeld {
		return e.hoverCursor
	}
	e.hoverMove(x, y)
	return e.hoverCursor
}

func (e *Editor) publishCursor(shape mygostyle.CursorShape) {
	e.hoverCursor = shape
	if e.cursorSig != nil {
		e.cursorSig.Set(shape)
	}
}

// OnWindowLayout caches geometry without calling Neovim on the UI thread.
func (e *Editor) OnWindowLayout(snapshot *winlayout.Snapshot) {
	e.layout.Store(snapshot)
	e.requestGridPaint()
}

func (e *Editor) pointerCursor() mygostyle.CursorShape {
	if !e.hoverKnown || e.cw <= 0 || e.ch <= 0 || e.hoverX < 0 || e.hoverY < 0 {
		return mygostyle.CursorDefault
	}
	var off bool
	e.Model.Read(func(s *grid.State) { off = s.MouseOff })
	cols, rows := e.Model.Size()
	s := e.layout.Load()
	if off || s == nil || s.Cols != cols || s.Rows != rows {
		return mygostyle.CursorDefault
	}
	// Hover is not clamped: padding outside the grid is not a separator.
	switch s.At(int(e.hoverY/e.ch), int(e.hoverX/e.cw)) {
	case winlayout.Column:
		return mygostyle.CursorResizeColumn
	case winlayout.Row:
		return mygostyle.CursorResizeRow
	default:
		return mygostyle.CursorDefault
	}
}

// scroll sends the wheel steps of a scroll event to the grid cell under the
// pointer, where Neovim picks the window to scroll. While Neovim's 'mouse'
// option is off for the mode it is in (the mouse_off event) the steps are
// dropped, as a terminal Neovim would. It takes the event, so that
// MyGo does not look for a scroll container around the editor; before the
// first frame has measured a cell it takes nothing.
func (e *Editor) onScroll(ev ui.ScrollEvent) bool {
	if e.cw <= 0 || e.ch <= 0 {
		return false
	}
	steps := e.wheel.Steps(ev, e.cw, e.ch, time.Now())
	var off bool
	e.Model.Read(func(s *grid.State) { off = s.MouseOff })
	if len(steps) > 0 && !off {
		cols, rows := e.Model.Size()
		row, col := input.CellAt(ev.X, ev.Y, e.cw, e.ch, cols, rows)
		for _, s := range steps {
			e.be.Mouse("wheel", s.Action, s.Modifier, row, col)
		}
	}
	return true
}
