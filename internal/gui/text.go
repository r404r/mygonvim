package gui

import (
	"github.com/egoist/mygo/ui"

	"github.com/r404r/mygonvim/internal/grid"
	"github.com/r404r/mygonvim/internal/input"
)

// The editor is the text input client of its grid. The composition lives in
// the translator, not in the Neovim buffer, until it is committed.

func (e *Editor) imeWanted() bool {
	var mode string
	e.Model.Read(func(s *grid.State) { mode = s.Mode })
	return input.IMEWanted(mode)
}

func (e *Editor) NoInputMethod() bool { return !e.imeWanted() }

// ReadOnly is false: the grid takes keys. It is here so the editor
// implements TextInputOptions and NoInputMethod is read.
func (e *Editor) ReadOnly() bool { return false }

func (e *Editor) TextForRange(rg ui.TextInputRange) (string, ui.TextInputRange) {
	s := e.tr.Preedit
	n := ui.UTF16Len(s)
	start := min(max(rg.Start, 0), n)
	end := min(max(rg.End, start), n)
	return s[ui.UTF16ByteOffset(s, start):ui.UTF16ByteOffset(s, end)], ui.TextInputRange{Start: start, End: end}
}

func (e *Editor) Selection() ui.TextInputSelection {
	at := utf16IndexAtRune(e.tr.Preedit, e.tr.PreeditCaret)
	return ui.TextInputSelection{Range: ui.TextInputRange{Start: at, End: at}}
}

func (e *Editor) MarkedRange() (ui.TextInputRange, bool) {
	if e.tr.Preedit == "" {
		return ui.TextInputRange{}, false
	}
	return ui.TextInputRange{Start: 0, End: ui.UTF16Len(e.tr.Preedit)}, true
}

func (e *Editor) ReplaceText(_ *ui.TextInputRange, text string) {
	// Committed text is a key in every mode. NoInputMethod only keeps
	// composition out; Normal mode still turns "i" into a command.
	keys, _ := e.tr.Text(text)
	if keys != "" {
		e.be.Input(keys)
	}
	e.requestGridPaint()
}

func (e *Editor) SetMarkedText(_ *ui.TextInputRange, text string, sel ui.TextInputRange) {
	if !e.imeWanted() {
		return
	}
	e.tr.Compose(text, runeIndexAtUTF16(text, sel.End))
	e.requestGridPaint()
}

func (e *Editor) UnmarkText() {
	if e.tr.Preedit == "" && e.tr.PreeditCaret == 0 {
		return
	}
	e.tr.Preedit, e.tr.PreeditCaret = "", 0
	e.requestGridPaint()
}

func (e *Editor) BoundsForRange(rg ui.TextInputRange) (ui.Rect, ui.TextInputRange, bool) {
	pre := e.tr.Preedit
	n := ui.UTF16Len(pre)
	start := min(max(rg.Start, 0), n)
	end := min(max(rg.End, start), n)
	cw, ch := e.cellDIP()
	row, col := e.caretCell()
	startRune := runeIndexAtUTF16(pre, start)
	endRune := runeIndexAtUTF16(pre, end)
	cells := cellsBefore(pre, endRune) - cellsBefore(pre, startRune)
	w := float32(cells) * cw
	if w < 1 {
		w = 1
	}
	x := float32(col)*cw + float32(cellsBefore(pre, startRune))*cw
	return ui.Rect{X: x, Y: float32(row) * ch, W: w, H: ch}, ui.TextInputRange{Start: start, End: end}, true
}

func (e *Editor) IndexForPoint(p ui.Point) (int, bool) {
	cw, _ := e.cellDIP()
	if cw <= 0 {
		return 0, false
	}
	_, col := e.caretCell()
	cell := int((p.X - float32(col)*cw) / cw)
	if cell < 0 {
		cell = 0
	}
	pre := e.tr.Preedit
	acc, runes := 0, 0
	for _, r := range pre {
		w := runeCells(r)
		if acc+w > cell {
			break
		}
		acc += w
		runes++
	}
	return utf16IndexAtRune(pre, runes), true
}

// Command takes the Edit menu while the grid has the focus.
func (e *Editor) Command(name string, run bool) bool {
	switch name {
	case "paste", "undo", "redo", "selectAll", "copy", "cut":
		if !run {
			return true
		}
		return e.EditCommand(name)
	default:
		return false
	}
}

func (e *Editor) caretCell() (row, col int) {
	e.Model.Read(func(s *grid.State) { row, col = s.CurRow, s.CurCol })
	return row, col
}

func (e *Editor) cellDIP() (cw, ch float32) {
	cw, ch = e.cw, e.ch
	if cw == 0 {
		cw, ch = e.cur.Size*0.6, e.cur.Size*1.3
	}
	return cw, ch
}

func utf16Units(r rune) int {
	if r > 0xFFFF {
		return 2
	}
	return 1
}

func runeIndexAtUTF16(s string, units int) int {
	if units <= 0 {
		return 0
	}
	n, i := 0, 0
	for _, r := range s {
		if n >= units {
			return i
		}
		n += utf16Units(r)
		i++
	}
	return i
}

func utf16IndexAtRune(s string, runes int) int {
	if runes <= 0 {
		return 0
	}
	n, i := 0, 0
	for _, r := range s {
		if i >= runes {
			return n
		}
		n += utf16Units(r)
		i++
	}
	return n
}
