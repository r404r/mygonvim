package gui

import "github.com/r404r/mygonvim/internal/grid"

// requestGridPaint asks for the grid to be drawn again. A flush from any
// goroutine schedules one main-thread repaint; further flushes before that
// repaint runs still notify Hooks.Invalidate, and the repaint reads the
// model as it is then. Before the view exists, the first Draw paints the
// model, so nothing is queued. View applies a background that arrived
// this early, once the view can post.
func (e *Editor) requestGridPaint() {
	if e.hooks.Invalidate != nil {
		e.hooks.Invalidate()
	}
	e.uiMu.Lock()
	if !e.paintScheduled.CompareAndSwap(false, true) {
		e.uiMu.Unlock()
		return
	}
	post := e.post
	if post == nil {
		e.paintScheduled.Store(false)
		e.uiMu.Unlock()
		return
	}
	e.uiMu.Unlock()
	post(func() {
		e.uiMu.Lock()
		e.paintScheduled.Store(false)
		el := e.gridEl
		e.uiMu.Unlock()
		e.syncChrome()
		if el.Valid() {
			el.Repaint()
		}
	})
}

// syncChrome applies what a frame used to read while building the view:
// Neovim's background, and the pointer shape when it is not dragging.
func (e *Editor) syncChrome() {
	if e.cfg.Chrome != nil {
		var background string
		var version uint64
		e.Model.Read(func(s *grid.State) { background, version = s.Background, s.BackgroundVersion })
		if version != e.backgroundVersion {
			e.backgroundVersion = version
			if e.hooks.ApplyAppearance != nil {
				e.hooks.ApplyAppearance(background)
			}
		}
	}
	if e.hoverKnown && !e.hoverHeld && e.cursorSig != nil {
		next := e.pointerCursor()
		if next != e.cursorSig.Peek() {
			e.publishCursor(next)
		}
	}
}
