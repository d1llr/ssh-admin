package windows

import (
	"example.com/fyne-test/services"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func CreateMainWindow(app fyne.App, sshSvc *services.SSHService) fyne.Window {
	windowLabel := "SSH-ADMIN"
	myWindow := CreateWindow(app, windowLabel)
	content := widget.NewButton("Create new connection", func() {
		connWin := CreateConnectionWindow(app, sshSvc)
		connWin.Show()
	})

	myWindow.SetContent(content)
	return myWindow
}
