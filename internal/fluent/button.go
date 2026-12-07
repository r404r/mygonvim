package fluent

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type shadow struct {
	blur  float32
	color s.Color
}

type buttonFace struct {
	fill, text   s.Color
	outer, inner shadow
}

type palette struct {
	normal, hover, pressed, disabled buttonFace
	inactiveText, focus              s.Color
	inactiveShadow                   shadow
}

func rgba(r, g, b, a uint8) s.Color {
	return s.Hex("#" + hexByte(r) + hexByte(g) + hexByte(b) + hexByte(a))
}

func hexByte(v uint8) string { return string(hexDigits[v>>4]) + string(hexDigits[v&0xf]) }

const hexDigits = "0123456789abcdef"

// All colors use byte alpha; shadow offsets are (0, 1) DIP with zero spread.
var buttonPalettes = [2]palette{
	{
		normal:       buttonFace{rgba(255, 255, 255, 184), rgba(0, 0, 0, 230), shadow{2, rgba(0, 0, 0, 36)}, shadow{0, rgba(255, 255, 255, 180)}},
		hover:        buttonFace{rgba(255, 255, 255, 235), rgba(0, 0, 0, 230), shadow{3, rgba(0, 0, 0, 46)}, shadow{}},
		pressed:      buttonFace{rgba(0, 0, 0, 20), rgba(0, 0, 0, 230), shadow{}, shadow{2, rgba(0, 0, 0, 40)}},
		disabled:     buttonFace{fill: rgba(255, 255, 255, 102), text: rgba(0, 0, 0, 97)},
		inactiveText: rgba(0, 0, 0, 140), focus: rgba(0, 95, 184, 230), inactiveShadow: shadow{1, rgba(0, 0, 0, 20)},
	},
	{
		normal:       buttonFace{rgba(255, 255, 255, 20), rgba(255, 255, 255, 230), shadow{2, rgba(0, 0, 0, 102)}, shadow{0, rgba(255, 255, 255, 28)}},
		hover:        buttonFace{rgba(255, 255, 255, 36), rgba(255, 255, 255, 230), shadow{3, rgba(0, 0, 0, 128)}, shadow{}},
		pressed:      buttonFace{rgba(0, 0, 0, 70), rgba(255, 255, 255, 230), shadow{}, shadow{2, rgba(0, 0, 0, 90)}},
		disabled:     buttonFace{fill: rgba(255, 255, 255, 10), text: rgba(255, 255, 255, 97)},
		inactiveText: rgba(255, 255, 255, 128), focus: rgba(140, 190, 255, 230), inactiveShadow: shadow{1, rgba(0, 0, 0, 60)},
	},
}

func buttonStyle(dark, active, hovered, pressed, disabled bool) (buttonFace, s.Color) {
	i := 0
	if dark {
		i = 1
	}
	p := buttonPalettes[i]
	f := p.normal
	if hovered {
		f = p.hover
	}
	if pressed {
		f = p.pressed
	}
	if !active {
		f.text = p.inactiveText
		if !hovered && !pressed {
			f.outer, f.inner = p.inactiveShadow, shadow{}
		}
	}
	if disabled {
		f = p.disabled
	}
	return f, p.focus
}

func faceAttrs(f buttonFace) s.Attr {
	var list []s.BoxShadow
	if f.outer.color.A != 0 {
		list = append(list, s.BoxShadow{Y: 1, Blur: f.outer.blur, Color: f.outer.color})
	}
	if f.inner.color.A != 0 {
		list = append(list, s.BoxShadow{Y: 1, Blur: f.inner.blur, Color: f.inner.color, Inset: true})
	}
	shadow := s.Shadow(s.BoxShadow{})
	if len(list) > 0 {
		shadow = s.Shadow(list[0], list[1:]...)
	}
	return s.Of(s.Background(f.fill), s.TextColor(f.text), shadow)
}

// StyleButton preserves the control's label, padding and action.
// A caller that disabled the button clears the focus ring after this returns.
func StyleButton(b ui.Element) ui.Element {
	c := ui.Current()
	active := c.WindowActive()
	b.Style(s.Radius(4), s.BorderWidth(0), s.Dynamic(func() s.Attr {
		dark := c.Theme().Dark
		on := active.Get()
		base, _ := buttonStyle(dark, on, false, false, false)
		hover, _ := buttonStyle(dark, on, true, false, false)
		pressed, _ := buttonStyle(dark, on, true, true, false)
		disabled, _ := buttonStyle(dark, on, false, false, true)
		return s.Of(faceAttrs(base), s.Hover(faceAttrs(hover)), s.Pressed(faceAttrs(pressed)), s.Disabled(faceAttrs(disabled)))
	}))
	b.DimDisabled(false).FocusRing(true).FocusRingOffset(-2)
	ui.Effect(func() {
		_, focus := buttonStyle(c.Theme().Dark, true, false, false, false)
		b.FocusRingColor(focus)
	})
	return b
}
