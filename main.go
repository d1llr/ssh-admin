package main

import (
	"context"
	"embed"
	"ssh-admin/internal/ui"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

func main() {
	// Create an instance of the app structure
	app := ui.SshAdmin()
	sshSvc := ui.NewSSHService()

	// Create application with options
	err := wails.Run(&options.App{
		Title:            "ssh-admin",
		Width:            1024,
		Height:           768,
		Assets:           assets,
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup: func(ctx context.Context) {
			sshSvc.Startup(ctx)
		},

		Bind: []interface{}{
			app,
			sshSvc,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
