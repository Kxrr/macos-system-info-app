package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

// awakeKeep holds the power assertions that keep the screen and the system
// from sleeping, until stop releases them.
type awakeKeep struct {
	ids []uint32
}

// awakePath is the file that remembers whether screen wake was left on.
func awakePath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "awake"), nil
}

// loadAwake reports whether screen wake was on when the app last quit.
func loadAwake() bool {
	path, err := awakePath()
	if err != nil {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(data)) == "1"
}

func saveAwake(on bool) {
	path, err := awakePath()
	if err != nil {
		log.Println("awake: ", err)
		return
	}
	value := "0\n"
	if on {
		value = "1\n"
	}
	if err := os.WriteFile(path, []byte(value), 0o644); err != nil {
		log.Println("awake: ", err)
	}
}