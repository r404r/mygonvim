package about

import (
	"context"
	"os"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/r404r/mygonvim/internal/fluent"
)

type Window interface {
	Show()
	Focus()
	Restore()
	Invalidate()
	Close()
}
type Factory func(view func(), closed func()) Window

type Controller struct {
	Fluent    bool
	Process   Process
	Icon      ui.ImageSource
	Query     func(context.Context) (Info, error)
	Services  Services
	NewWindow Factory
	Dispatch  func(func())
	window    Window
	model     *viewModel
}

type viewModel struct {
	fluent     bool
	process    *ui.Signal[Process]
	icon       ui.ImageSource
	paths      *ui.Signal[[]Path]
	nvim       *ui.Signal[string]
	status     *ui.Signal[string]
	services   Services
	dispatch   func(func())
	invalidate func()
	close      func()
}

func (m *viewModel) ensure() {
	if m.nvim == nil {
		m.nvim = ui.NewSignal("Loading…")
	}
	if m.status == nil {
		m.status = ui.NewSignal("")
	}
	if m.process == nil {
		m.process = ui.NewSignal(Process{})
	}
	if m.paths == nil {
		m.paths = ui.NewSignalFunc[[]Path](nil, nil)
	}
}

// UpdateProcess runs on the UI thread, including while About is already open.
func (c *Controller) UpdateProcess(p Process) {
	c.Process = p
	if m := c.model; m != nil {
		m.ensure()
		m.process.Set(p)
		paths := append([]Path(nil), m.paths.Peek()...)
		for i := range paths {
			switch paths[i].Label {
			case settingsLabel:
				paths[i].Value = p.Settings
			case logLabel:
				paths[i].Value = p.Log
			case nvimLabel:
				paths[i].Value = p.Nvim
			}
		}
		m.paths.Set(paths)
		m.invalidate()
	}
}

// Open is called on the UI thread. It never waits for Neovim.
func (c *Controller) Open() {
	if c.window != nil {
		c.window.Restore()
		c.window.Show()
		c.window.Focus()
		return
	}
	m := &viewModel{fluent: c.Fluent, icon: c.Icon, services: c.Services, dispatch: c.Dispatch}
	m.ensure()
	m.process.Set(c.Process)
	m.nvim.Set("Loading…")
	loading := Info{Errors: map[string]string{}}
	for _, key := range []string{"config", "data", "state", "cache"} {
		loading.Errors[key] = "Loading…"
	}
	m.paths.Set(Paths(c.Process, loading, os.Stat))
	c.model = m
	w := c.NewWindow(m.view, func() { c.window = nil; c.model = nil })
	c.window = w
	m.invalidate = w.Invalidate
	m.close = w.Close
	process := c.Process
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		info, err := c.Query(ctx)
		if err != nil {
			info = Info{Errors: map[string]string{}}
			for _, key := range []string{"config", "data", "state", "cache"} {
				info.Errors[key] = err.Error()
			}
		}
		paths := Paths(process, info, os.Stat)
		c.Dispatch(func() {
			if c.model != m {
				return
			}
			version := info.Version
			if version == "" {
				version = "Unavailable"
				if err != nil {
					version += ": " + err.Error()
				}
			}
			m.nvim.Set(version)
			m.paths.Set(paths)
			c.UpdateProcess(c.Process)
		})
	}()
}

func (m *viewModel) act(action string, path Path) {
	go func() {
		status := m.services.Act(action, path)
		m.dispatch(func() { m.ensure(); m.status.Set(status); m.invalidate() })
	}()
}

func (m *viewModel) link(url string) {
	go func() {
		err := m.services.OpenExternal(url)
		m.dispatch(func() {
			m.ensure()
			m.status.Set("Opened browser.")
			if err != nil {
				m.status.Set("Open link failed: " + err.Error())
			}
			m.invalidate()
		})
	}()
}

func (m *viewModel) view() {
	m.ensure()
	ui.Shortcut(0, ui.KeyEscape, func() {
		if m.close != nil {
			m.close()
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			if m.icon != nil {
				ui.Image(func() ui.ImageSource { return m.icon }).Style(s.Width(72), s.Height(72))
			}
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text(func() string { return "MyGoNVim " + m.process.Get().Version }).Style(s.FontSize(22), s.FontWeight(s.Bold))
				ui.Text("Author: r404r")
				ui.Text("MIT · Copyright (c) 2026 r404r")
			})
		})
		ui.Row().Style(s.Gap(10)).Children(func() {
			m.button("GitHub").OnClick(func() { m.link(Website) })
			m.button("License").OnClick(func() { m.link(LicenseURL) })
		})
		ui.Text(Website).Selectable()
		ui.Text(func() string {
			portable := "No"
			if m.process.Get().Portable {
				portable = "Yes"
			}
			return "Portable mode: " + portable
		})
		ui.Text(func() string { return "Login shell environment: " + m.process.Get().LoginEnv }).Style(s.Width(s.Fill)).Selectable()
		ui.Text(func() string { return "Neovim: " + m.nvim.Get() }).Style(s.Width(s.Fill)).Selectable()
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				ui.For(m.paths, func(p Path) string { return p.Label }, func(p Path) {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text(p.Label).Style(s.FontWeight(s.Bold))
						value := p.Value
						if value == "" {
							value = "Unavailable"
							if p.Error != "" {
								if p.Error == "Loading…" {
									value = p.Error
								} else {
									value += ": " + p.Error
								}
							}
						}
						// Constrained text wraps by default; selection keeps the complete path.
						ui.Text(value).Style(s.Width(s.Fill)).Selectable()
						if p.Value != "" {
							ui.Row().Style(s.Gap(8)).Children(func() {
								m.button("Copy").OnClick(func() { m.act("copy", p) })
								m.button("Show in folder").OnClick(func() { m.act("reveal", p) })
								m.button("Open directory").OnClick(func() { m.act("open", p) })
							})
						}
					})
				})
			})
		})
		ui.Text(m.status).Style(s.Width(s.Fill)).Selectable()
	})
}

func (m *viewModel) button(label string) ui.Element {
	b := ui.Button(label)
	if m.fluent {
		fluent.StyleButton(b)
	}
	return b
}
