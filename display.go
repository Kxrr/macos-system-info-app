package main

// resolutionOption is one of the scaled sizes the menu offers for the
// built-in display.
type resolutionOption struct {
	width, height int
	label         string
}

// resolutionOptions are the three sizes of the built-in Retina display:
// More Space, Default, and Larger Text.
var resolutionOptions = []resolutionOption{
	{1680, 1050, "1680 × 1050（更多空间）"},
	{1440, 900, "1440 × 900（默认）"},
	{1280, 800, "1280 × 800（更大文字）"},
}

// resolutionLabels are the segments of the panel's resolution control.
var resolutionLabels = []string{
	"1680×1050",
	"1440×900",
	"1280×800",
}

// resolutionIndex returns the option of the current resolution, or -1
// when the display is at another size.
func resolutionIndex() int {
	width, height := currentResolution()
	for i, res := range resolutionOptions {
		if res.width == width && res.height == height {
			return i
		}
	}
	return -1
}