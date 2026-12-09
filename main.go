// 系统信息 is a macOS menu bar app that shows the machine's current IP,
// Bonjour hostname, login user and home directory, each with a copy button.
//
//	go tool mygo dev    # develop with live reload
//	go tool mygo build  # package the app
package main

import (
	"log"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// app holds what the panel shows and the window it shows in. All of it is
// read and changed on the main thread, by tray callbacks and the view.
type app struct {
	tray        *mygo.Tray
	panel       *mygo.Window // the open panel, or nil
	settingsWin *mygo.Window // the shortcut window, or nil
	shortcut    string       // the global shortcut's accelerator

	ip       string
	hostName string
	hostname string
	username string
	home     string
	updated  time.Time

	copiedKey     string
	copiedUntil   time.Time
	resolutionErr string
	resolutions   []resolutionOption
	awake         *awakeKeep
	awakeErr      string
}

// field is one line of the panel: a label and the value to copy.
type field struct {
	key   string
	label string
	value string
}

func (a *app) fields() []field {
	return []field{
		{"ip", "当前 IP 地址", a.ip},
		{"username", "当前登录用户", a.username},
		{"hostname", "主机名", a.hostName},
		{"home", "用户 Home 目录", a.home},
		{"bonjour", "Bonjour 主机名", a.hostname},
	}
}

func (a *app) view(c *ui.Context) {
	t := c.Theme()
	if a.copiedKey != "" && time.Now().After(a.copiedUntil) {
		a.copiedKey = ""
	}

	c.Root().Background(ui.Transparent)
	box := ui.Column(c)
	switch {
	case c.Vibrancy(): // over the popover's material on macOS
	case runtime.GOOS == "windows": // which rounds and outlines the flyout
		box.Background(t.Surface)
	default:
		box.Background(t.Surface).Radius(10).Border(1, t.Border)
	}
	box.Padding(16).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Grow(1).Gap(1).Children(func() {
				ui.Text(c, "My 系统信息!!").FontSize(16).Bold()
				sub := "macOS 本机信息"
				if !a.updated.IsZero() {
					sub = "更新于 " + a.updated.Format("15:04:05")
				}
				ui.Text(c, sub).FontSize(11).TextColor(t.TextMuted)
			})
			if ui.Button(c, "刷新").Label("重新读取系统信息").Tooltip("重新读取系统信息").Clicked() {
				a.refresh()
				c.Invalidate()
			}
		})
		// A thicker line between the heading and the table.
		ui.Box(c).Height(2).Shrink(0).Background(t.Border)
		for i, f := range a.fields() {
			if i > 0 {
				ui.Divider(c)
			}
			a.fieldRow(c, t, f)
		}
		if len(a.resolutions) > 0 {
			ui.Divider(c)
			ui.Column(c).Gap(6).Padding(4, 0).Children(func() {
				ui.Text(c, "分辨率").FontSize(10.5).TextColor(t.TextMuted)
				labels := make([]string, len(a.resolutions))
				for i := range a.resolutions {
					labels[i] = a.resolutions[i].label
				}
				index := resolutionIndex(a.resolutions)
				if index < 0 {
					index = 0
				}
				if ui.Segmented(c, &index, labels...).
					Label("分辨率").FontSize(labelFontSize(c, labels)).FillEqually().Changed() {
					res := a.resolutions[index]
					if err := setResolution(res.width, res.height); err != nil {
						log.Println("resolution: ", err)
						a.resolutionErr = err.Error()
					} else {
						a.resolutionErr = ""
					}
					c.Invalidate()
				}
				if a.resolutionErr != "" {
					ui.Text(c, "切换失败："+a.resolutionErr).
						FontSize(10.5).TextColor(t.Danger)
				}
			})
		}
		ui.Divider(c)
		ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(4, 0).Children(func() {
			var button ui.Element
			if a.awake != nil {
				button = ui.PrimaryButton(c, "屏幕常亮")
			} else {
				button = ui.Button(c, "屏幕常亮")
			}
			if button.Label("屏幕常亮").Tooltip("阻止 macOS 锁屏和关闭显示器").Clicked() {
				if a.awake != nil {
					a.awake.stop()
					a.awake = nil
					a.awakeErr = ""
					saveAwake(false)
				} else if keep, err := startAwake(); err != nil {
					log.Println("awake: ", err)
					a.awakeErr = err.Error()
				} else {
					a.awake = keep
					a.awakeErr = ""
					saveAwake(true)
				}
				c.Invalidate()
			}
			ui.Spacer(c)
			status := "未改动屏幕休眠策略"
			if a.awake != nil {
				status = "已阻止屏幕休眠与锁屏"
			}
			ui.Text(c, status).FontSize(10.5).TextColor(t.TextMuted)
		})
		if a.awakeErr != "" {
			ui.Text(c, "开启失败："+a.awakeErr).FontSize(10.5).TextColor(t.Danger)
		}
	})
}

func (a *app) fieldRow(c *ui.Context, t *ui.Theme, f field) {
	label := "复制"
	if a.copiedKey == f.key {
		label = "✓"
	}
	ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(4, 0).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, f.label).FontSize(10.5).TextColor(t.TextMuted)
			ui.Text(c, f.value).Font("monospace").FontSize(12.5).
				SingleLine().Ellipsis("…").Tooltip(f.value)
		})
		if ui.Button(c, label).Width(56).Label(label + "：" + f.label).
			Tooltip("复制" + f.label).Disabled(f.value == "").Clicked() {
			mygo.Clipboard.WriteText(f.value)
			a.copiedKey = f.key
			a.copiedUntil = time.Now().Add(1500 * time.Millisecond)
			c.After(1500 * time.Millisecond)
		}
	})
}

// panelMinWidth is the narrowest the panel gets; the resolution segments
// and the size of their text are measured against it.
const panelMinWidth = 360

// labelFontSize returns the largest size, up to 12, at which the widest
// label fits one segment of the resolution control in the panel, so that
// sizes from any display show whole.
func labelFontSize(c *ui.Context, labels []string) float32 {
	if len(labels) == 0 {
		return 12
	}
	width, _ := c.Size()
	if width < panelMinWidth {
		width = panelMinWidth
	}
	// The view's padding, each segment's share of the control, less the
	// control's border and padding and a segment's own padding.
	segment := (width-32)/float32(len(labels)) - 32
	var widest float32
	for _, label := range labels {
		if w, _ := c.MeasureText(0, ui.Span{Text: label, Size: 12}); w > widest {
			widest = w
		}
	}
	if widest == 0 || widest <= segment {
		return 12
	}
	size := 12 * segment / widest
	if size < 8.5 {
		size = 8.5
	}
	return size
}

// toggle opens the panel next to the menu bar icon, or closes it.
func (a *app) toggle() {
	if a.panel != nil {
		a.panel.Close()
		return
	}
	// Read the values again every time the panel opens, since the network
	// may have changed since the last time.
	a.refresh()
	a.copiedKey = ""
	a.panel = mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:       a.tray,
		Placement:  mygo.PlacementBottom,
		Gap:        6,
		Width:      400,
		Height:     320,
		MinWidth:   panelMinWidth,
		MaxWidth:   520,
		FitContent: true,
		Focusable:  true,
		Shadow:     true,
		Popover:    runtime.GOOS == "darwin",
		Content:    ui.View(a.view),
	})
	a.panel.OnClosed(func() { a.panel = nil })
}

// appVersion is the version the menu shows: the packaged app's, or a word
// for builds that have none.
func appVersion() string {
	if version := mygo.App.Version(); version != "" {
		return version
	}
	return "开发版"
}

// contextMenu is the tray icon's right-click menu, built each time it
// opens so that the items show the current state.
func (a *app) contextMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "显示系统信息", Click: func(*mygo.MenuItem, *mygo.Window) { a.toggle() }},
		{
			Label:    "设置快捷键…",
			Subtitle: prettyShortcut(a.shortcut),
			Click:    func(*mygo.MenuItem, *mygo.Window) { a.openShortcutSettings() },
		},
		{
			Label:   "开机自启",
			Type:    mygo.MenuItemCheckbox,
			Checked: mygo.App.OpenAtLogin(),
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				if err := mygo.App.SetOpenAtLogin(item.Checked); err != nil {
					log.Println("autostart: ", err)
					item.SetChecked(!item.Checked)
					mygo.Dialog.Error("无法修改开机自启", err.Error())
				}
			},
		},
		mygo.Separator(),
		{Label: "版本 " + appVersion(), Disabled: true},
		mygo.Separator(),
		{Role: mygo.RoleQuit, Label: "退出"},
	})
}

func (a *app) ready() {
	var err error
	a.tray, err = mygo.NewTray(mygo.TrayOptions{
		ID:             "system-info",
		Icon:           trayIcon(),
		IconIsTemplate: true,
		ToolTip:        "My 系统信息!! — 点击查看",
	})
	if err != nil {
		log.Fatal("tray: ", err)
	}

	menu := a.contextMenu()
	if runtime.GOOS == "linux" {
		// AppIndicator only supports menus, and tells nothing of clicks.
		a.tray.SetMenu(menu)
	} else {
		// Leave TrayOptions.Menu unset so the icon toggles the panel; the
		// menu is installed for the right-click popup only.
		a.tray.OnClick(a.toggle)
		a.tray.OnRightClick(func() {
			if a.panel != nil {
				a.panel.Close()
			}
			a.tray.SetMenu(a.contextMenu())
			defer a.tray.SetMenu(nil)
			a.tray.PopUpMenu()
		})
	}
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.awake != nil {
			a.awake.stop()
			a.awake = nil
		}
		a.tray.Destroy()
	})

	a.shortcut = loadShortcut()
	if err := mygo.GlobalShortcut.Register(a.shortcut, a.shortcutPressed); err != nil {
		log.Println("shortcut: ", err)
	}

	a.refresh()
	// Restore screen wake if it was left on when the app last quit.
	if loadAwake() {
		if keep, err := startAwake(); err != nil {
			log.Println("awake: ", err)
		} else {
			a.awake = keep
		}
	}
	// Ask without blocking the app's event loop.
	go a.askAutoStart()
}

func main() {
	a := &app{}
	mygo.App.SetName("My 系统信息!!")
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	// The panel is the app's only window: keep running as it closes.
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.WhenReady(a.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
