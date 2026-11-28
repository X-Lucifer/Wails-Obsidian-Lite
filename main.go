package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func main() {
	desktop := application.New(application.Options{
		Name: "Obsidian-Lite",
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(frontendAssets),
		},
	})
	window := desktop.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "main",
		Title:                      "Obsidian-Lite",
		Width:                      1440,
		Height:                     920,
		MinWidth:                   900,
		MinHeight:                  640,
		Frameless:                  true,
		BackgroundColour:           application.NewRGB(30, 30, 30),
		DefaultContextMenuDisabled: true,
	})
	desktop.RegisterService(application.NewService(newApp(desktop.Dialog, window)))

	if err := desktop.Run(); err != nil {
		log.Fatal(err)
	}
}
