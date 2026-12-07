package fluent

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/r404r/mygonvim/internal/appmenu"
)

func titleTester(items []*mygo.MenuItem, w, h int) *ui.Tester {
	b := NewTitleBar(items)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { b.View(); ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)) })
	}, float32(w), float32(h))
	tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138})
	tt.Frame()
	return tt
}

// drawnMenu is the open menu's rows. MyGo 1.0's Tester.Menu reads only a
// system menu, and this title bar draws its menus in the window.
func drawnMenu(tt *ui.Tester) []string {
	tree := tt.Access()
	if tree == nil {
		return nil
	}
	menu := -1
	for i, n := range tree.Nodes {
		if n.Role == ui.RoleMenu {
			menu = i
			break
		}
	}
	if menu < 0 {
		return nil
	}
	var out []string
	for _, n := range tree.Nodes {
		if n.Parent != menu {
			continue
		}
		switch n.Role {
		case ui.RoleSeparator:
			out = append(out, "-")
		case ui.RoleMenuItem, ui.RoleMenuItemCheckBox, ui.RoleMenuItemRadio:
			out = append(out, n.Label)
		}
	}
	return out
}

func chooseMenu(t *testing.T, tt *ui.Tester, path ...string) {
	t.Helper()
	for _, label := range path {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
}

func closeMenu(tt *ui.Tester) { tt.Key(0, ui.KeyEscape) }

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestTitleMenusUseTemplateActionsAndState(t *testing.T) {
	var calls []string
	var menu *mygo.Menu
	fm := &appmenu.FontMenu{Families: []string{"First", "Last"}, Sizes: []float32{12, 14}, Family: "First", Size: 12}
	fm.SetFamily = func(s string) { calls = append(calls, s); appmenu.SyncFont(menu, fm, s, fm.Size) }
	fm.SetSize = func(s float32) { calls = append(calls, fmt.Sprint(s)); appmenu.SyncFont(menu, fm, "Last", s) }
	menu = mygo.NewMenu(appmenu.Template("windows", appmenu.Actions{
		Font: fm, Open: func() { calls = append(calls, "open") }, Quit: func() { calls = append(calls, "exit") },
		Edit: func(s string) { calls = append(calls, s) }, About: func() { calls = append(calls, "about") },
	}))
	tt := titleTester(menu.Items(), 800, 480)
	for _, label := range []string{"File", "Edit", "Font", "Help"} {
		if !tt.HasText(label) {
			t.Fatal("missing " + label)
		}
	}
	for _, tc := range []struct {
		title string
		path  []string
		call  string
	}{
		{"File", []string{"Open…"}, "open"}, {"File", []string{"Exit"}, "exit"},
		{"Edit", []string{"Copy"}, "copy"}, {"Edit", []string{"Paste"}, "paste"},
		{"Help", []string{"About MyGoNVim"}, "about"}, {"Font", []string{"Family", "Last"}, "Last"}, {"Font", []string{"Size", "14"}, "14"},
	} {
		click(t, tt, tc.title)
		if tc.title == "File" && !reflect.DeepEqual(drawnMenu(tt), []string{"Open…", "-", "Exit"}) {
			t.Fatalf("File=%v", drawnMenu(tt))
		}
		chooseMenu(t, tt, tc.path...)
		if calls[len(calls)-1] != tc.call {
			t.Fatalf("actions=%v", calls)
		}
	}
	if !menu.ItemByID(appmenu.IDFontFamily+"Last").IsChecked() || menu.ItemByID(appmenu.IDFontFamily+"First").IsChecked() || !menu.ItemByID(appmenu.IDFontSize+"14").IsChecked() {
		t.Fatal("font checks not shared")
	}
	menu.ItemByID(appmenu.IDOpen).SetEnabled(false)
	n := len(calls)
	click(t, tt, "File")
	chooseMenu(t, tt, "Open…")
	if len(calls) != n {
		t.Fatal("disabled Open chosen")
	}
	closeMenu(tt)
	menu.ItemByID(appmenu.IDOpen).SetVisible(false)
	click(t, tt, "File")
	if !reflect.DeepEqual(drawnMenu(tt), []string{"-", "Exit"}) {
		t.Fatalf("hidden Open shown: %v", drawnMenu(tt))
	}
}

func TestHoverSwitchesOnlyWhileMenuOpen(t *testing.T) {
	tt := titleTester(appmenu.Template("windows", appmenu.Actions{}), 800, 480)
	move := func(label string) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatal(label)
		}
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Frame()
	}
	move("Edit")
	if len(drawnMenu(tt)) != 0 {
		t.Fatal("hover opened closed menu")
	}
	click(t, tt, "File")
	move("Edit")
	if !reflect.DeepEqual(drawnMenu(tt), []string{"Copy", "Paste"}) {
		t.Fatalf("Edit not shown: %v", drawnMenu(tt))
	}
	move("File")
	if !reflect.DeepEqual(drawnMenu(tt), []string{"Open…", "-", "Exit"}) {
		t.Fatalf("File not shown: %v", drawnMenu(tt))
	}
	closeMenu(tt)
	move("Help")
	if len(drawnMenu(tt)) != 0 {
		t.Fatal("hover reopened menu")
	}
}

func TestLongFontMenuCanChooseLastFamily(t *testing.T) {
	families := make([]string, 100)
	for i := range families {
		families[i] = fmt.Sprintf("Family %03d", i)
	}
	chosen := ""
	tt := titleTester(appmenu.Template("windows", appmenu.Actions{Font: &appmenu.FontMenu{Families: families, SetFamily: func(s string) { chosen = s }}}), 500, 160)
	click(t, tt, "Font")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	r, ok := tt.Find(families[99])
	if !ok || r.Y < 0 || r.Y+r.H > 160 {
		t.Fatalf("last family is not visible after End: %+v found=%v", r, ok)
	}
	tt.Key(0, ui.KeyEnter)
	if chosen != families[99] {
		t.Fatalf("chosen=%q", chosen)
	}
}

func TestTitleButtonsAvoidSystemButtons(t *testing.T) {
	for _, width := range []int{800, 400, 320} {
		tt := titleTester(appmenu.Template("windows", appmenu.Actions{Font: &appmenu.FontMenu{Sizes: []float32{14}}}), width, 480)
		r, ok := tt.Find("Help")
		if !ok || r.X+r.W > float32(width)-138 {
			t.Fatalf("width=%d Help=%+v reserve starts at %d", width, r, width-138)
		}
	}
}

func TestTitleMenuActionsAfterRebuildingChrome(t *testing.T) {
	chosen := 0
	tt := titleTester(appmenu.Template("windows", appmenu.Actions{Open: func() { chosen++ }}), 800, 480)
	for i := 0; i < 3; i++ {
		// Full screen removes the title controls, then restores them in a new build.
		tt.SetTitleBar(ui.TitleBar{})
		tt.Frame()
		if tt.HasText("File") {
			t.Fatal("title is visible in full screen")
		}
		tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138})
		tt.Frame()
		click(t, tt, "File")
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()
		if chosen != i+1 || len(drawnMenu(tt)) != 0 {
			t.Fatalf("round %d: actions=%d menu=%v", i, chosen, drawnMenu(tt))
		}
	}
}

func TestInactiveTitleTextPixels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tt := titleTester(appmenu.Template("windows", appmenu.Actions{}), 800, 480)
		tt.SetDark(dark)
		tt.Frame()
		r, _ := tt.Find("File")
		ink := func() uint8 {
			v := uint8(255)
			if dark {
				v = 0
			}
			for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
				for x := int(r.X) + 10; x < int(r.X+r.W)-10; x++ {
					p := tt.Image().RGBAAt(x, y).R
					if dark {
						v = max(v, p)
					} else {
						v = min(v, p)
					}
				}
			}
			return v
		}
		active := ink()
		original := append([]byte(nil), tt.Image().Pix...)
		tt.SetWindowActive(false)
		tt.Frame()
		inactive := ink()
		if dark && !(active > 200 && inactive > 100 && inactive < 190) || !dark && !(active < 60 && inactive > 80 && inactive < 180) {
			t.Fatalf("dark=%v text active=%d inactive=%d", dark, active, inactive)
		}
		tt.SetWindowActive(true)
		tt.Frame()
		if !bytes.Equal(original, tt.Image().Pix) {
			t.Fatal("active appearance was not restored")
		}
	}
}
