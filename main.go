package main

import (
	"example.com/fyne-test/services"
	"example.com/fyne-test/theme"
	"example.com/fyne-test/windows"
	"fyne.io/fyne/v2/app"
)

func main() {
	myApp := app.New()
	myApp.Settings().SetTheme(&theme.SSHTheme{})

	sshSvc := services.NewSSHService()

	mainWindow := windows.CreateMainWindow(myApp, sshSvc)
	mainWindow.Show()

	myApp.Run()
}
