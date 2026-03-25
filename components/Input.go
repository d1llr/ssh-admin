package components

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

type CapsuleEntry struct {
	widget.BaseWidget
	Entry  *innerEntry
	Border *canvas.Rectangle
	bg     *canvas.Rectangle
}

// цвета
var (
	borderNormal = color.NRGBA{0xCB, 0xCC, 0xC9, 0xFF}
	borderFocus  = color.NRGBA{0xF2, 0x8C, 0x28, 0xFF}
)

func NewCapsuleEntry(placeholder string) *CapsuleEntry {
	e := &CapsuleEntry{
		Entry: newInnerEntry(),
	}

	e.Entry.SetPlaceHolder(placeholder)
	e.Entry.onFocusGained = func() {
		// виджет уже в дереве, можно красить
		if e.Border != nil {
			e.animateBorder(borderNormal, borderFocus)
		}
	}
	e.Entry.onFocusLost = func() {
		if e.Border != nil {
			e.animateBorder(borderFocus, borderNormal)
		}
	}
	e.ExtendBaseWidget(e)
	return e
}

func (c *CapsuleEntry) animateBorder(from, to color.Color) {
	anim := canvas.NewColorRGBAAnimation(from, to, 150*time.Millisecond, func(col color.Color) {
		c.Border.StrokeColor = col
		canvas.Refresh(c.Border)
	})
	anim.Start()
}

type capsuleEntryRenderer struct {
	w      *CapsuleEntry
	bg     *canvas.Rectangle
	border *canvas.Rectangle
}

type innerEntry struct {
	widget.Entry
	onFocusGained func()
	onFocusLost   func()
}

func newInnerEntry() *innerEntry {
	e := &innerEntry{}
	e.ExtendBaseWidget(e)
	return e
}

type transparentEntryRenderer struct {
	fyne.WidgetRenderer
}

func (t *transparentEntryRenderer) BackgroundColor() color.Color {
	return color.Transparent
}

func (e *innerEntry) CreateRenderer() fyne.WidgetRenderer {
	r := e.Entry.CreateRenderer()
	return &transparentEntryRenderer{r}
}

func (e *innerEntry) FocusGained() {
	if e.onFocusGained != nil {
		e.onFocusGained()
	}
}

func (e *innerEntry) FocusLost() {
	if e.onFocusLost != nil {
		e.onFocusLost()
	}
}

func (c *CapsuleEntry) CreateRenderer() fyne.WidgetRenderer {
	c.bg = canvas.NewRectangle(color.NRGBA{0xF2, 0xF3, 0xF0, 0xFF})
	c.bg.CornerRadius = 999

	// НЕ оранжевый по умолчанию
	c.Border = canvas.NewRectangle(color.NRGBA{0xCB, 0xCC, 0xC9, 0xFF})
	c.Border.CornerRadius = 999
	c.Border.StrokeWidth = 1

	return &capsuleEntryRenderer{
		w:      c,
		bg:     c.bg,
		border: c.Border,
	}
}

func (r *capsuleEntryRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.border.Resize(size)

	// паддинги текста внутри
	paddingX := float32(10)
	paddingY := float32(5)

	inner := fyne.NewSize(size.Width-2*paddingX, size.Height-2*paddingY)
	r.w.Entry.Resize(inner)
	r.w.Entry.Move(fyne.NewPos(paddingX, paddingY))
}

func (r *capsuleEntryRenderer) MinSize() fyne.Size {
	ms := r.w.Entry.MinSize()
	paddingX := float32(10)
	paddingY := float32(5)

	h := ms.Height + 2*paddingY
	if h < 30 { // дефолтная высота как в стиле
		h = 30
	}

	return fyne.NewSize(ms.Width+2*paddingX, h)
}

func (r *capsuleEntryRenderer) Refresh() {
	r.bg.Refresh()
	r.border.Refresh()
	r.w.Entry.Refresh()
}

//func (c *CapsuleEntry) FocusGained() {
//	// красим ВНЕШНЮЮ рамку при фокусе
//	fmt.Println("I have been focused")
//	c.border.StrokeColor = color.NRGBA{0xF2, 0x8C, 0x28, 0xFF} // твой оранжевый
//	canvas.Refresh(c)
//}
//
//func (c *CapsuleEntry) FocusLost() {
//	// возвращаем обычный цвет
//	c.border.StrokeColor = color.NRGBA{0xCB, 0xCC, 0xC9, 0xFF}
//	canvas.Refresh(c)
//}

// прокидываем ввод во внутренний Entry
func (c *CapsuleEntry) TypedRune(r rune)                     { c.Entry.TypedRune(r) }
func (c *CapsuleEntry) TypedKey(ev *fyne.KeyEvent)           { c.Entry.TypedKey(ev) }
func (r *capsuleEntryRenderer) BackgroundColor() color.Color { return color.Transparent }

func (r *capsuleEntryRenderer) Objects() []fyne.CanvasObject {
	// порядок: фон, рамка, сам Entry
	return []fyne.CanvasObject{r.bg, r.border, r.w.Entry}
}

func (r *capsuleEntryRenderer) Destroy() {}
