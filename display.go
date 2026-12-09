package main

// resolutionOption is one scaled size the built-in display offers.
type resolutionOption struct {
	width, height int
	label         string
}

// resolutionIndex returns the option of the current resolution, or -1 when
// the display is at a size the panel does not list.
func resolutionIndex(options []resolutionOption) int {
	width, height := currentResolution()
	for i, opt := range options {
		if opt.width == width && opt.height == height {
			return i
		}
	}
	return -1
}