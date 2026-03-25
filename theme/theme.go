package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	_ "embed"
)

// ---- embed шрифтов ----

//go:embed fonts/JetBrainsMono-Regular.ttf
var jetBrainsMonoRegular []byte

//go:embed fonts/JetBrainsMono-Bold.ttf
var jetBrainsMonoBold []byte

//go:embed fonts/Geist-Regular.ttf
var geistRegular []byte

//go:embed fonts/Geist-Bold.ttf
var geistBold []byte

type SSHTheme struct{}

var _ fyne.Theme = (*SSHTheme)(nil)

// Цвета (пример – можно дописать все токены из макета)
func (SSHTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary: // цвет primary-кнопки
		return color.NRGBA{R: 0xFF, G: 0x84, B: 0x00, A: 0xFF} // #FF8400
	case theme.ColorNameButton: // фон обычной кнопки
		return color.NRGBA{R: 0xFF, G: 0x84, B: 0x00, A: 0xFF}
	case theme.ColorNameBackground:
		return color.NRGBA{R: 0xF2, G: 0xF3, B: 0xF0, A: 0xFF} // фон

	// основной текст (лейблы, entries и т.п.)
	case theme.ColorNameForeground:
		return color.NRGBA{R: 0x22, G: 0x22, B: 0x2E, A: 0xFF} // например, #22222E

	// плейсхолдеры
	case theme.ColorNamePlaceHolder:
		return color.NRGBA{R: 0x87, G: 0x8E, B: 0x85, A: 0xFF} // muted
	case theme.ColorNameInputBackground:
		// фон внутри инпута почти прозрачный
		return color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x00}
	case theme.ColorNameInputBorder:
		// можно сделать прозрачным, чтобы рамка не рисовалась
		return color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x00}
	case theme.ColorNameFocus:
		return color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x00}
	}

	return theme.DefaultTheme().Color(name, variant)
}

// Шрифты: primary = JetBrains Mono, secondary = Geist
func (SSHTheme) Font(s fyne.TextStyle) fyne.Resource {
	// Моноширинный текст → JetBrains Mono
	if s.Monospace {
		if s.Bold {
			return fyne.NewStaticResource("JetBrainsMono-Bold.ttf", jetBrainsMonoBold)
		}
		return fyne.NewStaticResource("JetBrainsMono-Regular.ttf", jetBrainsMonoRegular)
	}

	// Остальное → Geist
	if s.Bold {
		return fyne.NewStaticResource("Geist-Bold.ttf", geistBold)
	}
	return fyne.NewStaticResource("Geist-Regular.ttf", geistRegular)
}

func (SSHTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (SSHTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
