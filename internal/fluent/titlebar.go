package fluent

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TitleBar reads the same objects used by the standard application menu.
// Its fields are owned by the UI thread.
type TitleBar struct {
	Items        *ui.Signal[[]*mygo.MenuItem]
	Window       *mygo.Window
	OnMenuClosed func()
	open         []*ui.Signal[bool]
	hadMenu      bool
}

// NewTitleBar holds items. A later Set wakes the buttons.
func NewTitleBar(items []*mygo.MenuItem) *TitleBar {
	return &TitleBar{Items: ui.NewSignalFunc[[]*mygo.MenuItem](items, nil)}
}

func (b *TitleBar) ensureItems() *ui.Signal[[]*mygo.MenuItem] {
	if b.Items == nil {
		b.Items = ui.NewSignalFunc[[]*mygo.MenuItem](nil, nil)
	}
	return b.Items
}

// SetItems shows items in the title row. Every set rebuilds the buttons,
// including a slice that compares equal, so a replaced Font menu appears.
func (b *TitleBar) SetItems(items []*mygo.MenuItem) { b.ensureItems().Set(items) }

func (b *TitleBar) openAt(i int) *ui.Signal[bool] {
	for len(b.open) <= i {
		b.open = append(b.open, ui.NewSignal(false))
	}
	return b.open[i]
}

func (b *TitleBar) menuOpen() bool {
	for _, sig := range b.open {
		if sig.Peek() {
			return true
		}
	}
	return false
}

// View builds the title row. A menu that closes, or the bar hiding, returns
// the keyboard to OnMenuClosed.
func (b *TitleBar) View() {
	c := ui.Current()
	c.SetMenuPresentation(ui.PopoverMenus)
	// The toolkit otherwise paints its default root background over the material.
	vib := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vib.Get() && !c.Preferences().ReduceTransparency {
			return s.Background(s.Transparent)
		}
		return s.Attr{}
	}))
	bar := c.TitleBar()
	items := b.ensureItems()
	ui.Show(func() bool { return bar.Get().Height > 0 }, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Gap(4),
			s.Dynamic(func() s.Attr {
				tb := bar.Get()
				pad := s.Padding(0, tb.Right, 0, max(tb.Left, 8))
				paint, color := titleBarFill(vib.Get(), c.Preferences().ReduceTransparency, c.Theme().Dark)
				if paint {
					return s.Of(s.Height(tb.Height), pad, s.Background(color))
				}
				return s.Of(s.Height(tb.Height), pad, s.Background(s.Transparent))
			}),
		).DragWindow().Label("Title bar").Children(func() {
			ui.Dynamic(func() { b.buttons(items.Get()) })
		})
		b.watchMenus(c, items)
	})
}

func (b *TitleBar) buttons(list []*mygo.MenuItem) {
	for i, item := range list {
		if item == nil || !item.IsVisible() {
			continue
		}
		i, item := i, item
		open := b.openAt(i)
		button := ui.Button("").Key(item.Label).Label(item.Label).Style(s.Height(24), s.Padding(0, 10), s.Shrink(1)).Disabled(!item.IsEnabled())
		button.Children(func() { ui.Text(item.Label).Style(s.FontSize(12), s.SingleLine(true)) })
		button.PopoverMenuButton(func(m *ui.Menu) { b.menu(m, item.Submenu) }, ui.PopoverMenuButtonOptions{Open: open})
		StyleButton(button)
		if !item.IsEnabled() {
			button.FocusRing(false)
		}
		button.OnPointerMove(func(float32, float32) {
			if !item.IsEnabled() || !b.menuOpen() || open.Peek() {
				return
			}
			for j, sig := range b.open {
				sig.Set(j == i)
			}
		})
	}
}

func (b *TitleBar) watchMenus(c *ui.Context, items *ui.Signal[[]*mygo.MenuItem]) {
	ui.Effect(func() {
		list := items.Get()
		anyOpen := false
		for i := range list {
			if i < len(b.open) && b.open[i].Get() {
				anyOpen = true
			}
		}
		closed := b.hadMenu && !anyOpen
		b.hadMenu = anyOpen
		if !closed || b.OnMenuClosed == nil {
			return
		}
		b.OnMenuClosed()
		// A press on the drag region closes the menu, which returns the
		// keyboard, and then clears the focus so the window can move.
		// Put it back once that press has finished. A menu that opened
		// again, as a hover onto the next title, keeps the keys.
		fn := b.OnMenuClosed
		c.Post(func() {
			if !b.menuOpen() {
				fn()
			}
		})
	})
	ui.OnCleanup(func() {
		if !b.hadMenu {
			return
		}
		b.hadMenu = false
		if b.OnMenuClosed != nil {
			b.OnMenuClosed()
		}
	})
}

func (b *TitleBar) menu(m *ui.Menu, items []*mygo.MenuItem) {
	for _, item := range items {
		if !item.IsVisible() {
			continue
		}
		if item.Type == mygo.MenuItemSeparator {
			m.Separator()
			continue
		}
		var entry *ui.MenuItem
		if len(item.Submenu) > 0 {
			entry = m.Submenu(item.Label, func(sub *ui.Menu) { b.menu(sub, item.Submenu) })
		} else {
			entry = m.Item(item.Label)
		}
		entry.Disabled(!item.IsEnabled()).Trailing(item.Accelerator)
		if item.ID != "" {
			entry.ID(item.ID)
		}
		switch item.Type {
		case mygo.MenuItemCheckbox:
			entry.Checked(item.IsChecked())
		case mygo.MenuItemRadio:
			entry.Radio(item.IsChecked())
		}
		item := item
		entry.OnClick(func() {
			if !item.IsEnabled() {
				return
			}
			switch item.Type {
			case mygo.MenuItemCheckbox:
				item.SetChecked(!item.IsChecked())
			case mygo.MenuItemRadio:
				item.SetChecked(true)
			}
			if item.Click != nil {
				item.Click(item, b.Window)
			}
		})
	}
}
