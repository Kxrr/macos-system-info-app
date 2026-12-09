//go:build !darwin

package main

import "errors"

func startAwake() (*awakeKeep, error) {
	return nil, errors.New("屏幕常亮仅支持 macOS")
}

func (k *awakeKeep) stop() {}