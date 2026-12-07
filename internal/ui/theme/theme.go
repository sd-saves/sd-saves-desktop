package uitheme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var (
	ColorAmber       = color.NRGBA{R: 0xc8, G: 0x82, B: 0x08, A: 0xff}
	ColorGreen       = color.NRGBA{R: 0x22, G: 0xc5, B: 0x5e, A: 0xff}
	ColorBlue        = color.NRGBA{R: 0x3b, G: 0x82, B: 0xf6, A: 0xff}
	ColorGray        = color.NRGBA{R: 0x37, G: 0x41, B: 0x51, A: 0xff}
	ColorTextPrim    = color.NRGBA{R: 0xf1, G: 0xf5, B: 0xf9, A: 0xff}
	ColorTextSec     = color.NRGBA{R: 0x94, G: 0xa3, B: 0xb8, A: 0xff}
	ColorRowSelected = color.NRGBA{R: 0x2e, G: 0x30, B: 0x32, A: 0xff}

	colorBg        = color.NRGBA{R: 0x18, G: 0x18, B: 0x18, A: 0xff}
	colorSurface   = color.NRGBA{R: 0x24, G: 0x26, B: 0x28, A: 0xff}
	colorSeparator = color.NRGBA{R: 0x32, G: 0x32, B: 0x32, A: 0xff}
)

type Theme struct{}

func (Theme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colorBg
	case theme.ColorNameInputBackground:
		return colorSurface
	case theme.ColorNameButton:
		return colorSurface
	case theme.ColorNamePrimary:
		return ColorAmber
	case theme.ColorNameForegroundOnPrimary:
		return color.Black
	case theme.ColorNameForeground:
		return ColorTextPrim
	case theme.ColorNamePlaceHolder:
		return ColorTextSec
	case theme.ColorNameSeparator:
		return colorSeparator
	}
	return theme.DarkTheme().Color(name, variant)
}

func (Theme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DarkTheme().Font(style)
}

func (Theme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DarkTheme().Icon(name)
}

func (Theme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DarkTheme().Size(name)
}
