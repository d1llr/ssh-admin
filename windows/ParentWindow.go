package windows

import "fyne.io/fyne/v2"

func CreateWindow(app fyne.App, label string) fyne.Window {
	myWindow := app.NewWindow(label)
	myWindow.Resize(fyne.NewSize(1200, 800))
	return myWindow
}
