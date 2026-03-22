package buttons

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

type PrimaryButton struct {
	widget.Button
}

func NewPrimaryButton(label string, tapped func()) *PrimaryButton {
	b := &PrimaryButton{}
	b.ExtendBaseWidget(b)
	b.Text = label
	b.OnTapped = tapped
	return b
}

type primaryButtonRenderer struct {
	btn   *PrimaryButton
	bg    *canvas.Rectangle
	label *canvas.Text
	objs  []fyne.CanvasObject
}

func (b *PrimaryButton) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.NRGBA{R: 0xFF, G: 0x84, B: 0x00, A: 0xFF}) // #FF8400
	bg.CornerRadius = 999

	label := canvas.NewText(b.Text, color.Black)

	r := &primaryButtonRenderer{
		btn:   b,
		bg:    bg,
		label: label,
		objs:  []fyne.CanvasObject{bg, label},
	}
	return r
}

func (r *primaryButtonRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	// центрируем текст
	ls := r.label.MinSize()
	r.label.Move(fyne.NewPos(
		(size.Width-ls.Width)/2,
		(size.Height-ls.Height)/2,
	))
}

func (r *primaryButtonRenderer) MinSize() fyne.Size {
	ls := r.label.MinSize()

	// горизонталь: по 16 слева/справа
	width := ls.Width + 16*2

	// вертикаль: высота текста + 10+10, но не меньше 40
	height := ls.Height + 10*2
	if height < 40 {
		height = 40
	}

	return fyne.NewSize(width, height)
}

func (r *primaryButtonRenderer) Refresh() {
	r.label.Text = r.btn.Text
	r.label.Refresh()
}

func (r *primaryButtonRenderer) BackgroundColor() color.Color { return color.Transparent }
func (r *primaryButtonRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *primaryButtonRenderer) Destroy()                     {}
