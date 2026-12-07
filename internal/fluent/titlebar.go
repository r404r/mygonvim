package fluent

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TitleBar reads the same objects used by the standard application menu.
// Its fields are owned by the UI thread.
type TitleBar struct {
	Items   []*mygo.MenuItem
	Window  *mygo.Window
	open    []bool
	hadMenu bool
}

// View builds the title row and reports when focus should return to the editor.
func (b *TitleBar) View() bool {
	c := ui.Current()
	c.SetMenuPresentation(ui.PopoverMenus)
	// The toolkit otherwise paints its default root background over the material.
	// TODO(mygo 1.0): c.Vibrancy() returns a ui.Reader[bool] in 1.0: read it with Get in a binding to follow it
	if c.Vibrancy() && !c.Preferences().ReduceTransparency {
		c.Root().Style(s.Background(s.Transparent))
	}
	// TODO(mygo 1.0): c.TitleBar() returns a ui.Reader[ui.TitleBar] in 1.0: read it with Get in a binding to follow it
	tb := c.TitleBar()
	if tb.Height <= 0 {
		clear(b.open)
		closed := b.hadMenu
		b.hadMenu = false
		return closed
	}
	if len(b.open) != len(b.Items) {
		b.open = make([]bool, len(b.Items))
	}
	// TODO(mygo 1.0): .Height(tb.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(tb.Right) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Height(tb.Height), s.NoShrink(true), s.Align(s.Center), s.Padding(0, tb.Right, 0, max(tb.Left, 8)), s.Gap(4)).DragWindow().Label("Title bar")
	// TODO(mygo 1.0): c.Vibrancy() returns a ui.Reader[bool] in 1.0: read it with Get in a binding to follow it
	if paint, color := titleBarFill(c.Vibrancy(), c.Preferences().ReduceTransparency, c.Theme().Dark); paint {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(color)
	}
	titleFocused := false
	row.Children(func() {
		buttons := make([]ui.Element, len(b.Items))
		anyOpen := false
		for _, open := range b.open {
			anyOpen = anyOpen || open
		}
		hover := -1
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, item := range b.Items {
			if !item.IsVisible() {
				continue
			}
			button := ui.Button("").Key(item.Label).Label(item.Label).Style(s.Height(24), s.Padding(0, 10), s.Shrink(1)).Disabled(!item.IsEnabled())
			button.Children(func() { ui.Text(item.Label).Style(s.FontSize(12), s.SingleLine(true)) })
			buttons[i] = button
			// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
			if _, _, over := button.PointerPosition(); over && item.IsEnabled() {
				hover = i
			}
		}
		// Decide before building any menu, so switching works in either direction.
		if anyOpen && hover >= 0 && !b.open[hover] {
			clear(b.open)
			b.open[hover] = true
		}
		for i, item := range b.Items {
			if !item.IsVisible() {
				continue
			}
			button := buttons[i]
			button.PopoverMenuButton(func(m *ui.Menu) { b.menu(m, item.Submenu) }, ui.PopoverMenuButtonOptions{Open: &b.open[i]})
			StyleButton(button)
			titleFocused = titleFocused || button.Focused()
		}
	})
	open := false
	for _, on := range b.open {
		open = open || on
	}
	closed := (b.hadMenu || titleFocused) && !open
	b.hadMenu = open
	return closed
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
		if entry.Chosen() && item.IsEnabled() {
			switch item.Type {
			case mygo.MenuItemCheckbox:
				item.SetChecked(!item.IsChecked())
			case mygo.MenuItemRadio:
				item.SetChecked(true)
			}
			if item.Click != nil {
				item.Click(item, b.Window)
			}
		}
	}
}
