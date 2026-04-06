package windows

import (
	"example.com/fyne-test/buttons"
	"example.com/fyne-test/components"
	"example.com/fyne-test/services"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func CreateMainWindow(app fyne.App, sshSvc *services.SSHService) fyne.Window {
	windowLabel := "SSH-ADMIN"
	myWindow := CreateWindow(app, windowLabel)
	textConfig := components.DefaultTextConfig

	//grid1
	addSSHConnectionBtn := buttons.NewPrimaryButtonWithSize("+ Add Connection", func() {
		connWin := CreateConnectionWindow(app, sshSvc)
		connWin.Show()
	}, fyne.NewSize(300, 300))

	// todo: заменить на нужную функцию
	importKeyBtn := buttons.NewPrimaryButtonWithSize("Import Key", func() {

	}, fyne.NewSize(300, 300))

	//addSSHConnectionBtn.Resize(fyne.NewSize(200, 20))
	addSSHConnectionBtn.Refresh()

	// todo: добавить нужный шрифт
	sshConnectionsTextConfig := textConfig
	sshConnectionsTextConfig.Text = "SSH Connections"
	sshConnectionsTextConfig.TextSize = 32

	underSshConnectionsTextConfig := textConfig
	underSshConnectionsTextConfig.Text = "Store, organize and connect to servers with saved SSH credentials."

	content := container.NewHBox(
		container.NewVBox(components.NewTextWithConfig(sshConnectionsTextConfig), components.NewTextWithConfig(underSshConnectionsTextConfig)),
		layout.NewSpacer(),
		container.NewStack(importKeyBtn),
		container.NewStack(addSSHConnectionBtn),
	)

	//grid2 todo: доделать контейнер 2
	label2 := widget.NewLabel("NULL CONTAINER2")

	content2 := container.NewHBox(
		label2,
	)
	//grid3 todo: доделать контейнер 3
	label3 := widget.NewLabel("NULL CONTAINER2")

	content3 := container.NewHBox(
		label3,
	)

	//grid4 todo: доделать контейнер 4
	label4 := widget.NewLabel("NULL CONTAINER2")

	content4 := container.NewHBox(
		label4,
	)

	mainContent := container.NewVBox(content, content2, content3, content4)

	myWindow.SetContent(mainContent)
	return myWindow
}
