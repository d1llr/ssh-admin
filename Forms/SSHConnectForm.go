package Forms

import (
	"example.com/fyne-test/buttons"
	"example.com/fyne-test/components"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type SSHForm struct {
	HostEntry *widget.Entry
	UserEntry *widget.Entry
	PassEntry *widget.Entry
	Content   fyne.CanvasObject
	OnConnect func(host, user, pass string)
}

func NewSSHForm() *SSHForm {
	f := &SSHForm{
		HostEntry: widget.NewEntry(),
		UserEntry: widget.NewEntry(),
		PassEntry: widget.NewPasswordEntry(),
	}

	nameInput := components.NewCapsuleEntry("prod_eu_web_01")
	nameField := container.NewVBox(
		widget.NewLabel("Connection Name"),
		nameInput,
	)

	hostLabel := widget.NewLabel("Host / Address")
	hostEntry := widget.NewEntry()
	hostEntry.SetPlaceHolder("192.168.1.24 or ssh.example.com")

	portLabel := widget.NewLabel("Port")
	portEntry := widget.NewEntry()
	portEntry.SetPlaceHolder("22")

	hostField := container.NewVBox(hostLabel, hostEntry)
	portField := container.NewVBox(portLabel, portEntry)

	// две колонки
	hostPortRow := container.New(layout.NewGridLayout(2),
		hostField,
		portField,
	)

	f.HostEntry.SetPlaceHolder("host")
	f.UserEntry.SetPlaceHolder("username")
	f.PassEntry.SetPlaceHolder("password")

	connectBtn := buttons.NewPrimaryButton("Connect", func() {
		if f.OnConnect != nil {
			f.OnConnect(f.HostEntry.Text, f.UserEntry.Text, f.PassEntry.Text)
		}
	})
	minC := connectBtn.MinSize()

	wrap := container.NewGridWrap(minC, connectBtn) // всегда минимум
	f.Content = container.NewVBox(
		widget.NewSeparator(),
		nameField,
		hostPortRow,
		wrap,
	)

	return f
}
