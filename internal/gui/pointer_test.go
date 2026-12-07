package gui

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPointerCapturedOutsideWindowAndClamped(t *testing.T) {
	e := newEnv(t, 640, 400)
	x, y := cellCenter(e, 2, 3)
	e.tt.Press(ui.Point{X: float32(x), Y: float32(y)}, 0)
	e.tt.MoveTo(ui.Point{X: float32(x + 1), Y: float32(y + 1)})
	e.tt.MoveTo(ui.Point{X: -100, Y: -100})
	e.tt.MoveTo(ui.Point{X: 10000, Y: 10000})
	e.tt.Release(ui.Point{X: 10000, Y: 10000})
	cols, rows := e.ed.Model.Size()
	want := []mouseCall{
		{"left", "press", "", 3, 2},
		{"left", "drag", "", 0, 0},
		{"left", "drag", "", rows - 1, cols - 1},
		{"left", "release", "", rows - 1, cols - 1},
	}
	if got := e.mouse(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v; want %v", got, want)
	}
}

func TestPointerCaptureCancellationStillReleases(t *testing.T) {
	e := newEnv(t, 640, 400)
	e.tt.SetFocused(true)
	x, y := cellCenter(e, 2, 3)
	e.tt.Press(ui.Point{X: float32(x), Y: float32(y)}, 0)
	e.ed.OnRedraw(ev("mouse_off"))
	e.tt.SetFocused(false)
	want := []mouseCall{{"left", "press", "", 3, 2}, {"left", "release", "", 3, 2}}
	if got := e.mouse(); !reflect.DeepEqual(got, want) {
		t.Fatalf("lost canceled release: %v; want %v", got, want)
	}
}

func TestPointerMouseOffDropsWholeGesture(t *testing.T) {
	e := newEnv(t, 640, 400)
	e.ed.OnRedraw(ev("mouse_off"))
	e.tt.Press(ui.Point{X: 20, Y: 20}, 0)
	e.ed.OnRedraw(ev("mouse_on"))
	e.tt.MoveTo(ui.Point{X: 100, Y: 100})
	e.tt.Release(ui.Point{X: 100, Y: 100})
	if got := e.mouse(); len(got) != 0 {
		t.Fatalf("partial gesture: %v", got)
	}
	e.tt.ClickAt(ui.Point{X: 20, Y: 20})
	if got := e.mouse(); len(got) != 2 || got[0].action != "press" || got[1].action != "release" {
		t.Fatalf("next click: %v", got)
	}
}

func TestPointerButtonsAndModifiersReachBackend(t *testing.T) {
	for button, name := range []string{"left", "right", "middle"} {
		e := newEnv(t, 640, 400)
		x, y := cellCenter(e, 4, 5)
		for _, kind := range []ui.PointerEventKind{ui.PointerPress, ui.PointerRelease} {
			if !e.ed.point(ui.PointerEvent{Kind: kind, Button: button, X: float32(x), Y: float32(y), Mods: ui.Shift | ui.Ctrl | ui.Alt | ui.Super}) {
				t.Fatal("pointer not taken")
			}
		}
		want := []mouseCall{{name, "press", "SCAD", 5, 4}, {name, "release", "SCAD", 5, 4}}
		if got := e.mouse(); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v; want %v", got, want)
		}
	}
}

func TestPointerBeforeFirstFrameIsLeftAlone(t *testing.T) {
	be := &fake{}
	ed := NewEditor(be, Config{}, Hooks{})
	if ed.point(ui.PointerEvent{Kind: ui.PointerPress}) || len(be.mice) != 0 {
		t.Fatal("pointer taken before cell metrics are known")
	}
}

func TestPointerOverlappingButtonsReleaseNewestFirst(t *testing.T) {
	for button, name := range []string{"left", "right", "middle"} {
		if button == 0 {
			continue
		}
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, 640, 400)
			x, y := cellCenter(e, 2, 3)
			e.tt.Press(ui.Point{X: float32(x), Y: float32(y)}, 0)
			e.tt.PressButton(ui.Point{X: float32(x), Y: float32(y)}, button, 1)
			e.tt.ReleaseButton(ui.Point{X: float32(x), Y: float32(y)}, button)
			e.tt.Release(ui.Point{X: float32(x), Y: float32(y)})
			e.tt.MoveTo(ui.Point{X: float32(x + 20), Y: float32(y + 20)})
			x, y = cellCenter(e, 6, 4)
			e.tt.ClickAt(ui.Point{X: float32(x), Y: float32(y)})
			want := []mouseCall{
				{"left", "press", "", 3, 2}, {"left", "release", "", 3, 2},
				{name, "press", "", 3, 2}, {name, "release", "", 3, 2},
				{"left", "press", "", 4, 6}, {"left", "release", "", 4, 6},
			}
			if got := e.mouse(); !reflect.DeepEqual(got, want) {
				t.Fatalf("overlapping buttons: got %v; want %v", got, want)
			}
		})
	}
}

func TestPointerOverlappingButtonsLoseFocus(t *testing.T) {
	for button, name := range []string{"left", "right", "middle"} {
		if button == 0 {
			continue
		}
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, 640, 400)
			e.tt.SetFocused(true)
			x, y := cellCenter(e, 2, 3)
			e.tt.Press(ui.Point{X: float32(x), Y: float32(y)}, 0)
			e.tt.PressButton(ui.Point{X: float32(x), Y: float32(y)}, button, 1)
			e.ed.OnRedraw(ev("mouse_off"))
			e.tt.SetFocused(false)
			e.tt.ReleaseButton(ui.Point{X: float32(x), Y: float32(y)}, button)
			e.tt.Release(ui.Point{X: float32(x), Y: float32(y)})
			e.tt.SetFocused(true)
			e.ed.OnRedraw(ev("mouse_on"))
			e.tt.MoveTo(ui.Point{X: float32(x + 20), Y: float32(y + 20)})
			x, y = cellCenter(e, 6, 4)
			e.tt.ClickAt(ui.Point{X: float32(x), Y: float32(y)})
			want := []mouseCall{
				{"left", "press", "", 3, 2}, {"left", "release", "", 3, 2},
				{name, "press", "", 3, 2}, {name, "release", "", 3, 2},
				{"left", "press", "", 4, 6}, {"left", "release", "", 4, 6},
			}
			if got := e.mouse(); !reflect.DeepEqual(got, want) {
				t.Fatalf("focus loss: got %v; want %v", got, want)
			}
		})
	}
}
