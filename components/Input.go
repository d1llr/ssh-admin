package components

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

type CapsuleEntry struct {
	widget.BaseWidget
	Entry *widget.Entry
}

func NewCapsuleEntry(placeholder string) *CapsuleEntry {
	e := &CapsuleEntry{
		Entry: widget.NewEntry(),
	}
	e.Entry.SetPlaceHolder(placeholder)
	e.ExtendBaseWidget(e)
	return e
}

type capsuleEntryRenderer struct {
	w      *CapsuleEntry
	bg     *canvas.Rectangle
	border *canvas.Rectangle
}

func (w *CapsuleEntry) CreateRenderer() fyne.WidgetRenderer {
	// фон внутри капсулы (как на референсе: почти белый/светло‑серый)
	bg := canvas.NewRectangle(color.NRGBA{R: 0xF2, G: 0xF3, B: 0xF0, A: 0xFF}) // внутри капсулы
	bg.CornerRadius = 999

	border := canvas.NewRectangle(color.NRGBA{R: 0xCB, G: 0xCC, B: 0xC9, A: 0xFF}) // тонкий серый
	border.CornerRadius = 999
	border.StrokeWidth = 1

	return &capsuleEntryRenderer{
		w:      w,
		bg:     bg,
		border: border,
	}
}

func (r *capsuleEntryRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.border.Resize(size)

	// паддинги текста внутри
	paddingX := float32(20)
	paddingY := float32(10)

	inner := fyne.NewSize(size.Width-2*paddingX, size.Height-2*paddingY)
	r.w.Entry.Resize(inner)
	r.w.Entry.Move(fyne.NewPos(paddingX, paddingY))
}

func (r *capsuleEntryRenderer) MinSize() fyne.Size {
	ms := r.w.Entry.MinSize()
	paddingX := float32(20)
	paddingY := float32(10)

	h := ms.Height + 2*paddingY
	if h < 40 { // дефолтная высота как в стиле
		h = 40
	}

	return fyne.NewSize(ms.Width+2*paddingX, h)
}

func (r *capsuleEntryRenderer) Refresh() {
	r.bg.Refresh()
	r.border.Refresh()
	r.w.Entry.Refresh()
}

func (r *capsuleEntryRenderer) BackgroundColor() color.Color { return color.Transparent }

func (r *capsuleEntryRenderer) Objects() []fyne.CanvasObject {
	// порядок: фон, рамка, сам Entry
	return []fyne.CanvasObject{r.bg, r.border, r.w.Entry}
}

func (r *capsuleEntryRenderer) Destroy() {}
