package windows

import (
	"example.com/fyne-test/Forms"
	"example.com/fyne-test/card"
	"example.com/fyne-test/services"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/fyne-io/terminal"
)

func CreateConnectionWindow(app fyne.App, sshSvc *services.SSHService) fyne.Window {
	windowLabel := "Create SSH connection"
	w := CreateWindow(app, windowLabel)
	w.Resize(fyne.NewSize(400, 800))

	title := widget.NewLabelWithStyle(
		"Add SSH Connection",
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)
	subtitle := widget.NewLabel("Configure a new remote host for secure shell access.")
	subtitle.Alignment = fyne.TextAlignCenter
	form := Forms.NewSSHForm()

	form.OnConnect = func(host, user, pass string) {
		src := services.SSHClientSource{
			Host:     host,
			User:     user,
			Password: pass,
		}

		if err := sshSvc.Connect(src); err != nil {
			dialog.ShowError(err, w)
			return
		}

		in, out, err := sshSvc.Pipes()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}

		// создаём окно с терминалом
		termWin := app.NewWindow("SSH Terminal: " + host)
		t := terminal.New()

		go func() {
			_ = t.RunWithConnection(in, out)
			app.Quit() // или termWin.Close(), как хочешь
		}()

		termWin.SetContent(t)
		termWin.Resize(fyne.NewSize(400, 800))
		termWin.Show()
	}

	containerWrapper := container.NewVBox(
		title,
		subtitle,
		form.Content,
	)

	cardContainer := card.NewCardContainer(containerWrapper)

	root := container.NewCenter(cardContainer)
	w.SetContent(root)
	return w
}
