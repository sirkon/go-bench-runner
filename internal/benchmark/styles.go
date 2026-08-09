package benchmark

import (
	"github.com/charmbracelet/x/ansi"
)

var style styleData

type styleData struct {
	wip    ansi.Style
	happy  ansi.Style
	failed ansi.Style
}

func init() {
	style.wip = ansi.NewStyle(ansi.AttrItalic, ansi.AttrBrightCyanForegroundColor)
	style.happy = ansi.NewStyle(ansi.AttrBrightGreenForegroundColor)
	style.failed = ansi.NewStyle(ansi.AttrBrightRedForegroundColor)
}
