//go:build darwin

package main

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// CoreGraphics and CoreFoundation are reached through purego: macOS exposes
// no cgo-free Go binding, and the app is built without cgo.
type cgAPI struct {
	mainDisplayID     func() uint32
	getOnlineDisplays func(max uint32, displays *uint32, count *uint32) int32
	isBuiltin         func(display uint32) uint32
	copyAllModes      func(display uint32, options uintptr) uintptr
	copyMode          func(display uint32) uintptr
	modeWidth         func(mode uintptr) uintptr
	modeHeight        func(mode uintptr) uintptr
	modePixelWidth    func(mode uintptr) uintptr
	modePixelHeight   func(mode uintptr) uintptr
	usable            func(mode uintptr) uint32
	setMode           func(display uint32, mode uintptr, options uintptr) int32
	arrayCount        func(array uintptr) int
	arrayValue        func(array uintptr, index int) uintptr
	dictCreate        func(alloc uintptr, keys *uintptr, values *uintptr, count int, keyCB uintptr, valueCB uintptr) uintptr
	release           func(ptr uintptr)

	// showDuplicatesKey and trueValue are the CFString and CFBoolean the
	// options dictionary holds, so that CGDisplayCopyAllDisplayModes also
	// returns the HiDPI modes.
	showDuplicatesKey uintptr
	trueValue         uintptr
}

var (
	cgOnce sync.Once
	cg     cgAPI
	cgErr  error
)

func cgLoad() error {
	cgOnce.Do(func() {
		graphics, err := purego.Dlopen(
			"/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics",
			purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			cgErr = err
			return
		}
		foundation, err := purego.Dlopen(
			"/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation",
			purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			cgErr = err
			return
		}

		purego.RegisterLibFunc(&cg.mainDisplayID, graphics, "CGMainDisplayID")
		purego.RegisterLibFunc(&cg.getOnlineDisplays, graphics, "CGGetOnlineDisplayList")
		purego.RegisterLibFunc(&cg.isBuiltin, graphics, "CGDisplayIsBuiltin")
		purego.RegisterLibFunc(&cg.copyAllModes, graphics, "CGDisplayCopyAllDisplayModes")
		purego.RegisterLibFunc(&cg.copyMode, graphics, "CGDisplayCopyDisplayMode")
		purego.RegisterLibFunc(&cg.modeWidth, graphics, "CGDisplayModeGetWidth")
		purego.RegisterLibFunc(&cg.modeHeight, graphics, "CGDisplayModeGetHeight")
		purego.RegisterLibFunc(&cg.modePixelWidth, graphics, "CGDisplayModeGetPixelWidth")
		purego.RegisterLibFunc(&cg.modePixelHeight, graphics, "CGDisplayModeGetPixelHeight")
		purego.RegisterLibFunc(&cg.usable, graphics, "CGDisplayModeIsUsableForDesktopGUI")
		purego.RegisterLibFunc(&cg.setMode, graphics, "CGDisplaySetDisplayMode")
		purego.RegisterLibFunc(&cg.arrayCount, foundation, "CFArrayGetCount")
		purego.RegisterLibFunc(&cg.arrayValue, foundation, "CFArrayGetValueAtIndex")
		purego.RegisterLibFunc(&cg.dictCreate, foundation, "CFDictionaryCreate")
		purego.RegisterLibFunc(&cg.release, foundation, "CFRelease")

		addr, err := purego.Dlsym(graphics, "kCGDisplayShowDuplicateLowResolutionModes")
		if err != nil {
			cgErr = err
			return
		}
		cg.showDuplicatesKey = *(*uintptr)(unsafe.Pointer(addr))
		addr, err = purego.Dlsym(foundation, "kCFBooleanTrue")
		if err != nil {
			cgErr = err
			return
		}
		cg.trueValue = *(*uintptr)(unsafe.Pointer(addr))
	})
	return cgErr
}

// builtinDisplay returns the ID of the Mac's built-in display, or the main
// display when there is none.
func builtinDisplay() uint32 {
	var count uint32
	cg.getOnlineDisplays(0, nil, &count)
	if count == 0 {
		return cg.mainDisplayID()
	}
	ids := make([]uint32, count)
	cg.getOnlineDisplays(count, &ids[0], &count)
	for _, id := range ids {
		if cg.isBuiltin(id) != 0 {
			return id
		}
	}
	return cg.mainDisplayID()
}

// availableResolutions lists the scaled sizes macOS's Display settings
// offers for the built-in display: the HiDPI modes usable for the desktop
// whose aspect ratio is the panel's, from the largest down to the larger
// text sizes, with the current size added when it is another one.
func availableResolutions() []resolutionOption {
	if err := cgLoad(); err != nil {
		return nil
	}
	display := builtinDisplay()

	keys := []uintptr{cg.showDuplicatesKey}
	values := []uintptr{cg.trueValue}
	options := cg.dictCreate(0, &keys[0], &values[0], 1, 0, 0)
	if options != 0 {
		defer cg.release(options)
	}
	modes := cg.copyAllModes(display, options)
	if modes == 0 {
		return nil
	}
	defer cg.release(modes)

	type candidate struct {
		resolutionOption
		usable bool
	}
	type size struct{ width, height int }
	seen := map[size]bool{}
	var candidates []candidate
	nativeWidth, nativeHeight := 0, 0
	for i, n := 0, cg.arrayCount(modes); i < n; i++ {
		mode := cg.arrayValue(modes, i)
		width, height := int(cg.modeWidth(mode)), int(cg.modeHeight(mode))
		pixelWidth, pixelHeight := int(cg.modePixelWidth(mode)), int(cg.modePixelHeight(mode))
		if pixelWidth == width && pixelHeight == height {
			// A 1x mode. The largest one, by width and then height, is
			// the panel's native size.
			if width > nativeWidth || width == nativeWidth && height > nativeHeight {
				nativeWidth, nativeHeight = width, height
			}
			continue
		}
		if pixelWidth != width*2 || pixelHeight != height*2 {
			continue
		}
		if seen[size{width, height}] {
			continue
		}
		seen[size{width, height}] = true
		candidates = append(candidates, candidate{
			resolutionOption: resolutionOption{
				width:  width,
				height: height,
				label:  fmt.Sprintf("%d×%d", width, height),
			},
			usable: cg.usable(mode) != 0,
		})
	}

	currentWidth, currentHeight := currentResolution()
	if nativeWidth == 0 || nativeHeight == 0 {
		if currentWidth == 0 || currentHeight == 0 {
			return nil
		}
		nativeWidth, nativeHeight = currentWidth, currentHeight
	}
	nativeAspect := float64(nativeWidth) / float64(nativeHeight)

	out := make([]resolutionOption, 0, len(candidates))
	for _, c := range candidates {
		current := c.width == currentWidth && c.height == currentHeight
		if !c.usable && !current {
			continue
		}
		aspect := float64(c.width) / float64(c.height)
		if math.Abs(aspect-nativeAspect)/nativeAspect > 0.01 && !current {
			continue
		}
		out = append(out, c.resolutionOption)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].width > out[j].width })
	return out
}

// currentResolution returns the logical size of the built-in display.
func currentResolution() (int, int) {
	if err := cgLoad(); err != nil {
		return 0, 0
	}
	mode := cg.copyMode(builtinDisplay())
	if mode == 0 {
		return 0, 0
	}
	defer cg.release(mode)
	return int(cg.modeWidth(mode)), int(cg.modeHeight(mode))
}

// setResolution switches the built-in display to the HiDPI mode that looks
// like width × height.
func setResolution(width, height int) error {
	if err := cgLoad(); err != nil {
		return err
	}
	display := builtinDisplay()

	// The options dictionary shows the duplicate low-resolution modes, the
	// HiDPI ones among them.
	keys := []uintptr{cg.showDuplicatesKey}
	values := []uintptr{cg.trueValue}
	options := cg.dictCreate(0, &keys[0], &values[0], 1, 0, 0)
	if options != 0 {
		defer cg.release(options)
	}
	modes := cg.copyAllModes(display, options)
	if modes == 0 {
		return fmt.Errorf("无法读取显示模式")
	}
	defer cg.release(modes)

	var fallback, hidpi uintptr
	for i, n := 0, cg.arrayCount(modes); i < n; i++ {
		mode := cg.arrayValue(modes, i)
		if int(cg.modeWidth(mode)) != width || int(cg.modeHeight(mode)) != height {
			continue
		}
		if int(cg.modePixelWidth(mode)) == width*2 && int(cg.modePixelHeight(mode)) == height*2 {
			hidpi = mode
			break
		}
		if fallback == 0 {
			fallback = mode
		}
	}
	target := hidpi
	if target == 0 {
		target = fallback
	}
	if target == 0 {
		return fmt.Errorf("找不到 %d × %d 的显示模式", width, height)
	}
	if err := cg.setMode(display, target, 0); err != 0 {
		return fmt.Errorf("切换分辨率失败（CGError %d）", err)
	}
	return nil
}