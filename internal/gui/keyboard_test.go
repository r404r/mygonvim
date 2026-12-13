package gui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// darwinKeyboard models keyDown:'s handled gate before either insertText:
// (NoInputMethod) or interpretKeyEvents: (IME enabled). A parent observes keys
// the grid leaves unhandled through the real UI dispatch. Only those keys may
// produce text through the registered native client. Tester.Type would bypass
// the gate and hide a consumed typing key.
type darwinKeyboard struct {
	ed     *Editor
	be     *fake
	tt     *ui.Tester
	passed bool
}

func newDarwinKeyboard(t *testing.T, mode string) *darwinKeyboard {
	t.Helper()
	k := &darwinKeyboard{be: &fake{}}
	k.ed = NewEditor(k.be, Config{FontFamily: "monospace", FontSize: 14}, Hooks{})
	k.ed.tr.GOOS = "darwin"
	k.ed.OnRedraw(ev("mode_change", []any{mode, int64(0)}), ev("flush", []any{}))
	k.tt = ui.NewTester(func() {
		ui.Box().OnKey(func(ui.KeyEvent) bool {
			k.passed = true
			return false
		}).Children(k.ed.View)
	}, 640, 400)
	k.tt.SetFocused(true)
	k.tt.Frame()
	st := k.tt.TextInputState()
	if !st.Active || st.Client == nil || st.NoInputMethod != k.ed.NoInputMethod() {
		t.Fatal("grid did not register its native text client and mode policy")
	}
	return k
}

// down leaves the key held, so another down exercises typing without a release.
func (k *darwinKeyboard) down(mods ui.Modifiers, key ui.Key, text string) {
	k.passed = false
	k.tt.KeyPress(mods, key)
	if k.passed && mods&(ui.Ctrl|ui.Super) == 0 && text != "" {
		k.tt.TextInputState().Client.ReplaceText(nil, text)
		k.tt.Frame()
	}
}

func (k *darwinKeyboard) press(mods ui.Modifiers, key ui.Key, text string) {
	k.down(mods, key, text)
	k.tt.KeyRelease(mods, key)
}

func TestDarwinTypingReachesNativeTextClient(t *testing.T) {
	for _, mode := range []string{"normal", "insert", "cmdline_normal"} {
		t.Run(mode, func(t *testing.T) {
			k := newDarwinKeyboard(t, mode)
			for _, key := range []ui.Key{ui.KeyH, ui.KeyJ, ui.KeyK, ui.KeyL} {
				k.press(0, key, string('h'+rune(key-ui.KeyH)))
			}
			k.press(0, ui.Key1, "1")
			k.press(0, ui.KeySemicolon, ";")
			k.press(ui.Shift, ui.KeyA, "A")
			k.press(ui.Shift, ui.KeySemicolon, ":")
			k.press(0, ui.KeySpace, " ")
			k.press(ui.Shift, ui.KeyComma, "<")
			k.press(0, ui.KeyW, "w")
			want := []string{"h", "j", "k", "l", "1", ";", "A", ":", " ", "<lt>", "w"}
			if got := k.be.sent(); !slices.Equal(got, want) {
				t.Fatalf("native keyboard sent %q, want %q", got, want)
			}
		})
	}
}

func TestDarwinHandledKeysDoNotTypeAgain(t *testing.T) {
	k := newDarwinKeyboard(t, "normal")
	for _, c := range []struct {
		mods ui.Modifiers
		key  ui.Key
		text string
	}{
		{0, ui.KeyEnter, "\r"},
		{0, ui.KeyTab, "\t"},
		{0, ui.KeyBackspace, "\x7f"},
		{0, ui.KeyEscape, "\x1b"},
		{0, ui.KeyLeft, ""},
		{ui.Shift, ui.KeyRight, ""},
		{ui.Ctrl, ui.KeyW, "\x17"},
		{ui.Ctrl | ui.Alt, ui.KeyX, "x"},
	} {
		k.press(c.mods, c.key, c.text)
		if k.passed {
			t.Fatalf("acted-on key %v with modifiers %v reached native typing", c.key, c.mods)
		}
	}
	k.press(0, ui.KeyJ, "j")
	want := []string{"<CR>", "<Tab>", "<BS>", "<Esc>", "<Left>", "<S-Right>", "<C-w>", "<C-A-x>", "j"}
	if got := k.be.sent(); !slices.Equal(got, want) {
		t.Fatalf("native keyboard sent %q, want %q", got, want)
	}
}

func TestDarwinOptionCompositionAndHeldKey(t *testing.T) {
	for _, mode := range []string{"normal", "insert", "cmdline_normal"} {
		t.Run(mode, func(t *testing.T) {
			k := newDarwinKeyboard(t, mode)
			k.press(ui.Alt, ui.Key3, "£")
			k.press(ui.Alt, ui.KeyE, "") // dead key, no committed text yet
			if !k.passed {
				t.Fatal("Option dead key did not reach native typing")
			}
			k.press(0, ui.KeyE, "é")
			for range 3 {
				k.down(0, ui.KeyJ, "j")
			}
			k.tt.KeyRelease(0, ui.KeyJ)
			want := []string{"£", "é", "j", "j", "j"}
			if mode != "normal" {
				k.down(0, ui.KeyN, "")
				if !k.passed {
					t.Fatal("composition's initial key did not reach the input method")
				}
				client := k.tt.TextInputState().Client
				client.SetMarkedText(nil, "ni", ui.TextInputRange{Start: 2, End: 2})
				if got := k.be.sent(); !slices.Equal(got, want) {
					t.Fatalf("preedit reached the backend: %q", got)
				}
				// AppKit withholds Enter from OnKey while text is marked;
				// the input method commits through the native client instead.
				client.ReplaceText(nil, "你")
				k.tt.KeyRelease(0, ui.KeyN)
				want = append(want, "你")
				if _, marked := client.MarkedRange(); marked {
					t.Fatal("committed text left a marked range")
				}
			}
			if got := k.be.sent(); !slices.Equal(got, want) {
				t.Fatalf("native keyboard sent %q, want %q", got, want)
			}
		})
	}
}

func TestDarwinCommandKeyStaysWithMenus(t *testing.T) {
	k := newDarwinKeyboard(t, "insert")
	k.press(ui.Super, ui.KeyV, "v")
	if !k.passed || len(k.be.sent()) != 0 {
		t.Fatalf("Cmd+V was consumed or typed: passed=%v sent=%q", k.passed, k.be.sent())
	}
	k.ed.hooks.PasteClipboard = func() { k.be.Paste("clipboard") }
	if !k.tt.Command("paste") || !slices.Equal(k.be.pastes, []string{"clipboard"}) {
		t.Fatalf("native paste did not reach the backend once: %q", k.be.pastes)
	}
}

func TestNativeTextAfterHandledKeyIsDropped(t *testing.T) {
	for _, goos := range []string{"darwin", "windows", "linux"} {
		t.Run(goos, func(t *testing.T) {
			e := newEnv(t, 640, 400)
			e.ed.tr.GOOS = goos
			e.tt.SetFocused(true)
			client := e.tt.TextInputState().Client
			for _, c := range []struct {
				mods ui.Modifiers
				key  ui.Key
				text string
			}{
				{0, ui.KeyEnter, "\r"},
				{0, ui.KeyTab, "\t"},
				{ui.Ctrl, ui.KeyA, "\x01"},
			} {
				e.tt.KeyPress(c.mods, c.key)
				// Some platforms can still send text after a handled key.
				client.ReplaceText(nil, c.text)
				e.tt.KeyRelease(c.mods, c.key)
			}
			e.tt.KeyPress(0, ui.KeyJ)
			client.ReplaceText(nil, "j")
			e.tt.KeyRelease(0, ui.KeyJ)
			want := []string{"<CR>", "<Tab>", "<C-a>", "j"}
			if got := e.be.sent(); !slices.Equal(got, want) {
				t.Fatalf("native client sent %q, want %q", got, want)
			}
		})
	}
}
