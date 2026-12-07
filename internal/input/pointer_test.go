package input

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func ptr(kind ui.PointerEventKind, button int, mods ui.Modifiers) ui.PointerEvent {
	return ui.PointerEvent{Kind: kind, Button: button, Mods: mods}
}

func TestPointerButtonsActionsAndModifiers(t *testing.T) {
	for button, name := range []string{"left", "right", "middle"} {
		t.Run(name, func(t *testing.T) {
			var p Pointer
			for i, kind := range []ui.PointerEventKind{ui.PointerPress, ui.PointerMove, ui.PointerRelease} {
				got, taken := p.Handle(ptr(kind, button, ui.Shift|ui.Ctrl|ui.Alt|ui.Super), i, i+1, true)
				want := MouseEvent{name, []string{"press", "drag", "release"}[i], "SCAD", i, i + 1}
				if !taken || !slices.Equal(got, []MouseEvent{want}) {
					t.Fatalf("event %d: got %+v, taken=%v; want %+v", i, got, taken, want)
				}
			}
		})
	}
}

func TestPointerSuppressesDisabledGestureUntilRelease(t *testing.T) {
	var p Pointer
	for i, kind := range []ui.PointerEventKind{ui.PointerPress, ui.PointerMove, ui.PointerRelease} {
		got, taken := p.Handle(ptr(kind, 0, 0), i, i, i != 0)
		if !taken || len(got) != 0 {
			t.Fatalf("disabled gesture sent %+v, taken=%v", got, taken)
		}
	}
	got, _ := p.Handle(ptr(ui.PointerPress, 0, 0), 1, 1, true)
	if len(got) != 1 || got[0].Action != "press" {
		t.Fatalf("next gesture: %+v", got)
	}
}

func TestPointerReleasesAfterMouseOffOrCancellation(t *testing.T) {
	for _, canceled := range []bool{false, true} {
		var p Pointer
		p.Handle(ptr(ui.PointerPress, 0, 0), 1, 2, true)
		if got, _ := p.Handle(ptr(ui.PointerMove, 0, 0), 3, 4, false); len(got) != 0 {
			t.Fatalf("drag after mouse_off: %+v", got)
		}
		kind := ui.PointerRelease
		if canceled {
			kind = ui.PointerCancel
		}
		got, taken := p.Handle(ptr(kind, 0, 0), 3, 4, false)
		if !taken || !slices.Equal(got, []MouseEvent{{"left", "release", "", 3, 4}}) {
			t.Fatalf("canceled=%v: %+v, taken=%v", canceled, got, taken)
		}
		if got, taken := p.Handle(ptr(ui.PointerMove, 0, 0), 5, 6, true); taken || len(got) != 0 {
			t.Fatalf("drag after release: %+v, taken=%v", got, taken)
		}
	}
}

func TestPointerIgnoresHoverUnknownButtonsAndStationaryDrag(t *testing.T) {
	var p Pointer
	for _, ev := range []ui.PointerEvent{
		{Kind: ui.PointerMove, Button: -1},
		{Kind: ui.PointerMove}, {Kind: ui.PointerRelease},
		{Kind: ui.PointerPress, Button: 3},
	} {
		if got, taken := p.Handle(ev, 1, 1, true); taken || len(got) != 0 {
			t.Fatalf("took %+v: %+v", ev, got)
		}
	}
	p.Handle(ptr(ui.PointerPress, 0, 0), 1, 1, true)
	if got, taken := p.Handle(ptr(ui.PointerMove, 0, 0), 1, 1, true); !taken || len(got) != 0 {
		t.Fatalf("same cell: %+v, taken=%v", got, taken)
	}
}

func TestPointerNewDownReleasesPreviousGesture(t *testing.T) {
	for button, name := range []string{"left", "right", "middle"} {
		for _, enabled := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/enabled=%v", name, enabled), func(t *testing.T) {
				var p Pointer
				p.Handle(ptr(ui.PointerPress, 0, 0), 8, 9, true)
				got, taken := p.Handle(ptr(ui.PointerPress, button, ui.Ctrl), 1, 2, enabled)
				want := []MouseEvent{{"left", "release", "C", 1, 2}}
				if enabled {
					want = append(want, MouseEvent{name, "press", "C", 1, 2})
				}
				if !taken || !slices.Equal(got, want) {
					t.Fatalf("replacement: got %v, taken=%v; want %v", got, taken, want)
				}
				if button != 0 {
					for _, kind := range []ui.PointerEventKind{ui.PointerMove, ui.PointerRelease} {
						if got, taken := p.Handle(ptr(kind, 0, 0), 3, 4, true); taken || len(got) != 0 {
							t.Fatalf("old button: got %v, taken=%v", got, taken)
						}
					}
				}
				got, taken = p.Handle(ptr(ui.PointerCancel, button, 0), 3, 4, false)
				want = nil
				if enabled {
					want = []MouseEvent{{name, "release", "", 3, 4}}
				}
				if !taken || !slices.Equal(got, want) {
					t.Fatalf("release: got %v, taken=%v; want %v", got, taken, want)
				}
				got, taken = p.Handle(ptr(ui.PointerPress, 0, 0), 4, 5, true)
				if !taken || !slices.Equal(got, []MouseEvent{{"left", "press", "", 4, 5}}) {
					t.Fatalf("next press: got %v, taken=%v", got, taken)
				}
			})
		}
	}
}
