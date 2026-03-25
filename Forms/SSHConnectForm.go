package Forms

import (
	"fmt"

	"example.com/fyne-test/buttons"
	"example.com/fyne-test/components"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type SSHForm struct {
	HostEntry *components.CapsuleEntry
	UserEntry *components.CapsuleEntry
	PassEntry *components.CapsuleEntry
	Content   fyne.CanvasObject
	OnConnect func(host, user, pass string)
}

func newLabeledEntry(label, placeholder string) (*fyne.Container, *components.CapsuleEntry) {
	lbl := widget.NewLabel(label)
	entry := components.NewCapsuleEntry(placeholder)

	return container.New(
			layout.NewCustomPaddedVBoxLayout(1), // 4px между лейблом и инпутом
			lbl,
			entry,
		),
		entry

}

func NewSSHForm() *SSHForm {

	nameContainer, nameEntry := newLabeledEntry("Connection Name", "prod_eu_web_01")
	fmt.Print(nameEntry)

	hostContainer, hostEntry := newLabeledEntry("Host / Address", "192.168.1.24 or ssh.example.com")

	usernameContainer, usernameEntry := newLabeledEntry("Username", "zxcroma")

	passwordContainer, passwordEntry := newLabeledEntry("Password", "qwerty")

	f := &SSHForm{
		HostEntry: hostEntry,
		UserEntry: usernameEntry,
		PassEntry: passwordEntry,
	}

	connectBtn := buttons.NewPrimaryButton("Connect", func() {
		if f.OnConnect != nil {
			f.OnConnect(f.HostEntry.Entry.Text, f.UserEntry.Entry.Text, f.PassEntry.Entry.Text)
		}
	})
	minC := connectBtn.MinSize()

	wrap := container.NewGridWrap(minC, connectBtn) // всегда минимум
	f.Content = container.NewVBox(
		widget.NewSeparator(),
		nameContainer,
		hostContainer,
		usernameContainer,
		passwordContainer,
		wrap,
	)

	return f
}
