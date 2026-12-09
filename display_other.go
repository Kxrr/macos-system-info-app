//go:build !darwin

package main

import "errors"

func currentResolution() (int, int) { return 0, 0 }

func availableResolutions() []resolutionOption { return nil }

func setResolution(width, height int) error {
	return errors.New("分辨率切换仅支持 macOS")
}