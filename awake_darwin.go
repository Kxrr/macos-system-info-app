//go:build darwin

package main

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

// The screen is kept on with IOPM assertions, which macOS lists in
// `pmset -g assertions` and releases with the asking process. IOKit is
// reached through purego, as the app builds without cgo.
type powerAPI struct {
	cfStringCreate  func(alloc uintptr, cstr *byte, encoding uint32) uintptr
	cfRelease       func(ptr uintptr)
	assertionCreate func(assertionType uintptr, level uint32, name uintptr, id *uint32) int32
	assertionRelease func(id uint32) int32
}

var (
	powerOnce sync.Once
	power     powerAPI
	powerErr  error
)

const (
	// kCFStringEncodingUTF8
	cfStringEncodingUTF8 = 0x08000100
	// kIOPMAssertionLevelOn
	assertionLevelOn = 255
)

func loadPower() error {
	powerOnce.Do(func() {
		foundation, err := purego.Dlopen(
			"/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation",
			purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			powerErr = err
			return
		}
		iokit, err := purego.Dlopen(
			"/System/Library/Frameworks/IOKit.framework/IOKit",
			purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			powerErr = err
			return
		}
		purego.RegisterLibFunc(&power.cfStringCreate, foundation, "CFStringCreateWithCString")
		purego.RegisterLibFunc(&power.cfRelease, foundation, "CFRelease")
		purego.RegisterLibFunc(&power.assertionCreate, iokit, "IOPMAssertionCreateWithName")
		purego.RegisterLibFunc(&power.assertionRelease, iokit, "IOPMAssertionRelease")
	})
	return powerErr
}

func powerString(s string) uintptr {
	b := append([]byte(s), 0)
	return power.cfStringCreate(0, &b[0], cfStringEncodingUTF8)
}

// startAwake keeps the display and the system from sleeping: no automatic
// screen lock and no display power-off while it lasts.
func startAwake() (*awakeKeep, error) {
	if err := loadPower(); err != nil {
		return nil, err
	}
	keep := &awakeKeep{}
	for _, kind := range []string{"PreventUserIdleDisplaySleep", "PreventUserIdleSystemSleep"} {
		assertionType := powerString(kind)
		reason := powerString("My 系统信息!! 屏幕常亮")
		var id uint32
		result := power.assertionCreate(assertionType, assertionLevelOn, reason, &id)
		power.cfRelease(assertionType)
		power.cfRelease(reason)
		if result != 0 {
			keep.stop()
			return nil, fmt.Errorf("IOPMAssertionCreateWithName(%s) 返回 %d", kind, result)
		}
		keep.ids = append(keep.ids, id)
	}
	return keep, nil
}

func (k *awakeKeep) stop() {
	if k == nil {
		return
	}
	for _, id := range k.ids {
		power.assertionRelease(id)
	}
	k.ids = nil
}