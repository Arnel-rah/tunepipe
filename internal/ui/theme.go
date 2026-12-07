package ui

import "github.com/charmbracelet/lipgloss"

var (
	PrimaryPink   = lipgloss.Color("#c77b42")
	Violet        = lipgloss.Color("#d6a84f")
	VioletDim     = lipgloss.Color("#654d32")
	Magenta       = lipgloss.Color("#a85f3d")
	Cyan          = lipgloss.Color("#e8bf72")
	White         = lipgloss.Color("#f2e5c4")
	Lavender      = lipgloss.Color("#d8c39b")
	LavenderMuted = lipgloss.Color("#927b59")
	Red           = lipgloss.Color("#c65b45")
	Amber         = lipgloss.Color("#f0ad55")

	Background = lipgloss.Color("#100c07")
	Surface    = lipgloss.Color("#20180f")

	TextColor      = White
	TextDimColor   = Lavender
	TextMutedColor = LavenderMuted
)

type Theme struct {
	Bg        lipgloss.Color
	Surface   lipgloss.Color
	Violet    lipgloss.Color
	VioletDim lipgloss.Color
	Magenta   lipgloss.Color
	Cyan      lipgloss.Color
	White     lipgloss.Color
	Lavender  lipgloss.Color
	Muted     lipgloss.Color
	Red       lipgloss.Color
	Amber     lipgloss.Color
	Text      lipgloss.Color
	TextDim   lipgloss.Color
	TextMuted lipgloss.Color
}
