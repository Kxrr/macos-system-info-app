package main

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// defaultShortcut is used until the user records another one.
const defaultShortcut = "CmdOrCtrl+Alt+I"

// shortcutPressed brings the panel up from anywhere.
func (a *app) shortcutPressed() {
	mygo.App.Focus()
	a.toggle()
}

// applyShortcut registers acc as the global shortcut and remembers it. The
// old shortcut stays registered when the new one is taken.
func (a *app) applyShortcut(acc string) error {
	if acc == a.shortcut {
		return nil
	}
	if err := mygo.GlobalShortcut.Register(acc, a.shortcutPressed); err != nil {
		return err
	}
	if a.shortcut != "" {
		mygo.GlobalShortcut.Unregister(a.shortcut)
	}
	a.shortcut = acc
	if err := saveShortcut(acc); err != nil {
		log.Println("shortcut: ", err)
	}
	return nil
}

func shortcutPath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "shortcut"), nil
}

// loadShortcut reads the accelerator saved in the app's data directory.
func loadShortcut() string {
	path, err := shortcutPath()
	if err != nil {
		return defaultShortcut
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return defaultShortcut
	}
	acc := strings.TrimSpace(string(data))
	if acc == "" {
		return defaultShortcut
	}
	return acc
}

func saveShortcut(acc string) error {
	path, err := shortcutPath()
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(acc+"\n"), 0o644)
}

// acceleratorKeyName names a key as an accelerator does.
func acceleratorKeyName(key ui.Key) string {
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		return string(rune('A') + rune(key-ui.KeyA))
	case key >= ui.Key0 && key <= ui.Key9:
		return string(rune('0') + rune(key-ui.Key0))
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		return "F" + strconv.Itoa(int(key-ui.KeyF1)+1)
	}
	switch key {
	case ui.KeySpace:
		return "Space"
	case ui.KeyEnter:
		return "Enter"
	case ui.KeyTab:
		return "Tab"
	case ui.KeyBackspace:
		return "Backspace"
	case ui.KeyDelete:
		return "Delete"
	case ui.KeyInsert:
		return "Insert"
	case ui.KeyHome:
		return "Home"
	case ui.KeyEnd:
		return "End"
	case ui.KeyPageUp:
		return "PageUp"
	case ui.KeyPageDown:
		return "PageDown"
	case ui.KeyUp:
		return "Up"
	case ui.KeyDown:
		return "Down"
	case ui.KeyLeft:
		return "Left"
	case ui.KeyRight:
		return "Right"
	case ui.KeyMinus:
		return "-"
	case ui.KeyEqual:
		return "="
	case ui.KeyComma:
		return ","
	case ui.KeyPeriod:
		return "."
	case ui.KeySlash:
		return "/"
	case ui.KeySemicolon:
		return ";"
	case ui.KeyQuote:
		return "'"
	case ui.KeyBracketLeft:
		return "["
	case ui.KeyBracketRight:
		return "]"
	case ui.KeyBackslash:
		return "\\"
	case ui.KeyBackquote:
		return "`"
	}
	return ""
}

// acceleratorFor turns a key press into an accelerator, or "" when it
// cannot be one: a modifier alone, or no Command, Control or Option held.
func acceleratorFor(mods ui.Modifiers, key ui.Key) string {
	name := acceleratorKeyName(key)
	if name == "" || mods&(ui.Cmd|ui.Ctrl|ui.Alt) == 0 {
		return ""
	}
	parts := make([]string, 0, 5)
	if mods&ui.Cmd != 0 {
		parts = append(parts, "CmdOrCtrl")
	}
	if mods&ui.Ctrl != 0 && ui.Ctrl != ui.Cmd {
		parts = append(parts, "Ctrl")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	parts = append(parts, name)
	return strings.Join(parts, "+")
}

// prettyShortcut writes an accelerator with the symbols macOS shows.
func prettyShortcut(acc string) string {
	if acc == "" {
		return "未设置"
	}
	var b strings.Builder
	for _, part := range strings.Split(acc, "+") {
		switch part {
		case "CmdOrCtrl", "Cmd", "Command", "Super", "Meta", "Win":
			b.WriteString("⌘")
		case "Ctrl", "Control":
			b.WriteString("⌃")
		case "Alt", "Option":
			b.WriteString("⌥")
		case "Shift":
			b.WriteString("⇧")
		default:
			b.WriteString(part)
		}
	}
	return b.String()
}

// shortcutSettings is the window that records a new shortcut.
type shortcutSettings struct {
	app     *app
	win     *mygo.Window
	capture ui.Handle
	pending string
	message string
}

func (s *shortcutSettings) view(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
		ui.Text(c, "设置快捷键").FontSize(17).Bold()
		ui.Text(c, "点击下方区域，按下新的组合键（需包含 ⌘、⌃ 或 ⌥）。").
			FontSize(11).TextColor(t.TextMuted)

		box := ui.Box(c).Height(52).Focusable().AutoFocus().Bind(&s.capture).
			Padding(0, 12).Radius(8).Background(t.Surface).Border(1, t.Border)
		box.Children(func() {
			label, color := "点击后按下快捷键", t.TextMuted
			if s.pending != "" {
				label, color = prettyShortcut(s.pending), t.Text
			}
			ui.Text(c, label).FontSize(15).TextColor(color)
		})
		if box.Clicked() {
			s.capture.Focus()
		}
		box.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputKeyDown {
				return false
			}
			if ev.Key == ui.KeyEscape {
				s.pending, s.message = "", ""
				return true
			}
			acc := acceleratorFor(ev.Mods, ev.Key)
			if acc == "" {
				if ev.Key != ui.KeyUnknown {
					s.message = "这个按键需要同时按住 ⌘、⌃ 或 ⌥"
				}
				return true
			}
			s.pending, s.message = acc, ""
			return true
		})

		if s.message != "" {
			ui.Text(c, s.message).FontSize(11).TextColor(t.Danger)
		} else {
			ui.Text(c, "当前："+prettyShortcut(s.app.shortcut)).
				FontSize(11).TextColor(t.TextMuted)
		}

		ui.Row(c).Gap(8).Children(func() {
			ui.Spacer(c)
			ui.Button(c, "取消").OnClick(func() { s.win.Close() })
			ui.PrimaryButton(c, "保存").
				Disabled(s.pending == "" || s.pending == s.app.shortcut).
				OnClick(s.save)
		})
	})
}

func (s *shortcutSettings) save() {
	if err := s.app.applyShortcut(s.pending); err != nil {
		s.message = "无法注册该快捷键：" + err.Error()
		return
	}
	s.win.Close()
}

// openShortcutSettings shows the shortcut window, or brings it forward.
func (a *app) openShortcutSettings() {
	if a.settingsWin != nil {
		a.settingsWin.Show()
		a.settingsWin.Focus()
		return
	}
	s := &shortcutSettings{app: a}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:             "设置快捷键",
		Width:             380,
		Height:            220,
		UseContentSize:    true,
		Hidden:            true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		Content:           ui.View(s.view),
	})
	s.win = w
	a.settingsWin = w
	w.OnClosed(func() {
		if a.settingsWin == w {
			a.settingsWin = nil
		}
	})
	w.Show()
	w.Focus()
}