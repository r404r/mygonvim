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
					// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Color{R: 100, G: 100, B: 100, A: 255}), s.Padding(16)).Children(func() {
						if !reference {
							m.button(label)
							return
						}
						b := ui.Button(label)
						if enabled {
							// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
							// TODO(mygo 1.0): .InsetShadow is an attribute now: put s.InsetShadow(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .NoShadow is an attribute now: put s.NoShadow(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
							b.Radius(4).Border(0, s.Color{}).Background(s.Color{R: 255, G: 255, B: 255, A: 184}).TextColor(s.Color{A: 230}).NoShadow().
								Shadow(0, 1, 2, 0, s.Color{A: 36}).InsetShadow(0, 1, 0, 0, s.Color{R: 255, G: 255, B: 255, A: 180})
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
	m := &viewModel{fluent: true, nvim: "test", paths: []Path{{Label: "Settings", Value: "sample"}}}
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
