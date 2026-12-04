package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

// askAutoStart asks, once, on the first launch of a packaged build whether
// the app should start when the user logs in. The answer is remembered in
// the app's data directory, so the question never comes up again.
func (a *app) askAutoStart() {
	if mygo.IsDev() {
		return
	}
	if mygo.App.OpenAtLogin() || autoStartAsked() {
		return
	}
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Type:          mygo.MessageQuestion,
		Title:         "开机自启",
		Message:       "登录 macOS 时自动启动「My 系统信息!!」？",
		Detail:        "开启后，应用会在登录时自动运行在菜单栏。之后可以在菜单栏图标的右键菜单中修改。",
		Buttons:       []string{"暂不", "开启"},
		DefaultButton: 1,
		CancelButton:  0,
	})
	// Remember the answer, whether the user chose or dismissed the dialog.
	markAutoStartAsked()
	if err != nil {
		log.Println("autostart dialog: ", err)
		return
	}
	if res.Button != 1 {
		return
	}
	if err := mygo.App.SetOpenAtLogin(true); err != nil {
		log.Println("autostart: ", err)
		mygo.Dialog.Error("无法开启开机自启", err.Error())
	}
}

// autoStartAsked reports whether the app has already asked the user.
func autoStartAsked() bool {
	path, err := autoStartMarker()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

func markAutoStartAsked() {
	path, err := autoStartMarker()
	if err != nil {
		return
	}
	_ = os.WriteFile(path, []byte("asked\n"), 0o644)
}

func autoStartMarker() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart-asked"), nil
}