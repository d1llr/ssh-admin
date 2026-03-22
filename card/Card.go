package card

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

type CardContainer struct {
	widget.BaseWidget
	content fyne.CanvasObject
}

func NewCardContainer(content fyne.CanvasObject) *CardContainer {
	c := &CardContainer{content: content}
	c.ExtendBaseWidget(c)
	return c
}

type cardRenderer struct {
	card    *CardContainer
	bg      *canvas.Rectangle
	content fyne.CanvasObject
	objs    []fyne.CanvasObject
}

func (c *CardContainer) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}) // белый
	bg.CornerRadius = 16                                                       // радиус как на макете

	r := &cardRenderer{
		card:    c,
		bg:      bg,
		content: c.content,
		objs:    []fyne.CanvasObject{bg, c.content},
	}
	return r
}

func (r *cardRenderer) Layout(size fyne.Size) {
	// сам фон во всю карту
	r.bg.Resize(size)

	// внутренние отступы (как рамка формы внутри карты)
	padding := float32(24) // можно 32, как на макете
	inner := fyne.NewSize(size.Width-2*padding, size.Height-2*padding)
	r.content.Resize(inner)
	r.content.Move(fyne.NewPos(padding, padding))
}

func (r *cardRenderer) MinSize() fyne.Size {
	// минимум = контент + паддинги
	inner := r.content.MinSize()
	padding := float32(24)
	return fyne.NewSize(inner.Width+2*padding, inner.Height+2*padding)
}

func (r *cardRenderer) Refresh() {
	r.bg.Refresh()
	r.content.Refresh()
}

func (r *cardRenderer) BackgroundColor() color.Color { return color.Transparent }
func (r *cardRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *cardRenderer) Destroy()                     {}
