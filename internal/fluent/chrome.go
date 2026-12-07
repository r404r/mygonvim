// Package fluent supplies the Windows 11 window chrome and shared button look.
package fluent

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
)

const TitleBarHeight = 32

func UseChrome(goos string, build uint32) bool { return goos == "windows" && build >= 22000 }

// ConfigureWindow sets material at creation time, when the backing surface is chosen.
func ConfigureWindow(opts mygo.WindowOptions, enabled bool) mygo.WindowOptions {
	if enabled {
		opts.TitleBarStyle = mygo.TitleBarHidden
		opts.TitleBarHeight = TitleBarHeight
		opts.Vibrancy = mygo.VibrancyMica
	}
	return opts
}

// InstallMenu leaves Windows 11 without an application menu or accelerator table.
func InstallMenu(enabled bool, menu *mygo.Menu, install func(*mygo.Menu)) {
	if !enabled {
		install(menu)
	}
}

func titleBarFill(vibrancy, reduceTransparency, dark bool) (bool, s.Color) {
	if vibrancy && !reduceTransparency {
		return false, s.Color{}
	}
	if dark {
		// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
		return true, s.Color{R: 32, G: 32, B: 32, A: 255}
	}
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	return true, s.Color{R: 243, G: 243, B: 243, A: 255}
}

func appearanceFrom(background string) mygo.ThemeSource {
	switch background {
	case "dark":
		return mygo.ThemeDark
	case "light":
		return mygo.ThemeLight
	default:
		return mygo.ThemeSystem
	}
}

// ApplyAppearance is called on the UI thread after a background option change.
func ApplyAppearance(background string, app, buttons func(mygo.ThemeSource)) {
	source := appearanceFrom(background)
	app(source)
	buttons(source)
}
