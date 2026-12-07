package about

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAboutButtonReliefMatchesSpecification(t *testing.T) {
	for _, label := range []string{"GitHub", "License", "Copy", "Show in folder", "Open directory"} {
		for _, enabled := range []bool{false, true} {
			m := &viewModel{fluent: enabled}
			render := func(reference bool) *ui.Tester {
				tt := ui.NewTester(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(100, 100, 100)), s.Padding(16)).Children(func() {
						if !reference {
							m.button(label)
							return
						}
						b := ui.Button(label)
						if enabled {
							// Resting light face from the button specification: white at
							// alpha 184, black text at 230, a drop shadow and a white inset.
							b.Style(
								s.Radius(4),
								s.BorderWidth(0),
								s.Background(s.Hex("#ffffffb8")),
								s.TextColor(s.Hex("#000000e6")),
								s.Shadow(
									s.BoxShadow{Y: 1, Blur: 2, Color: s.Hex("#00000024")},
									s.BoxShadow{Y: 1, Color: s.Hex("#ffffffb4"), Inset: true},
								),
							)
							b.DimDisabled(false).FocusRing(true).FocusRingOffset(-2).FocusRingColor(s.Hex("#005fb8e6"))
						}
					})
				}, 240, 80)
				tt.Frame()
				return tt
			}
			got, want := render(false), render(true)
			if !bytes.Equal(got.Image().Pix, want.Image().Pix) {
				t.Fatalf("%s fluent=%v radius, fill or shadows differ", label, enabled)
			}
		}
	}
}

func TestAboutFluentViewHasNoEditorTitles(t *testing.T) {
	m := &viewModel{fluent: true}
	m.ensure()
	m.nvim.Set("test")
	m.paths.Set([]Path{{Label: "Settings", Value: "sample"}})
	tt := ui.NewTester(m.view, 720, 780)
	tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138})
	tt.Frame()
	for _, title := range []string{"File", "Edit", "Font", "Help"} {
		if _, ok := tt.Find(title); ok {
			t.Fatal("editor title in About: " + title)
		}
	}
	for _, label := range []string{"GitHub", "License", "Copy", "Show in folder", "Open directory"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatal("missing button " + label)
		}
	}
}
