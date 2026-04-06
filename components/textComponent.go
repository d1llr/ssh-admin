package components

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

type TextConfig struct {
	Color     color.Color
	Text      string
	TextSize  float32
	TextStyle fyne.TextStyle
}

var DefaultTextConfig = TextConfig{
	Color:     color.Black,
	Text:      "Default Text",
	TextSize:  16.0,
	TextStyle: fyne.TextStyle{},
}

func NewTextWithConfig(cfg TextConfig) *canvas.Text {
	t := canvas.NewText(cfg.Text, cfg.Color)
	t.TextSize = cfg.TextSize
	t.TextStyle = cfg.TextStyle
	return t
}
