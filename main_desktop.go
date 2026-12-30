//go:build gui

package main

import (
	"context"
	"embed"
	"flag"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend
var desktopAssets embed.FS

func main() {
	testMode := flag.Bool("test", false, "Load the Peacock test profile")
	flag.Parse()
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	app := &DesktopApp{home: home, configDir: configDir, testMode: *testMode}
	title, instanceID := "ICA Archives", "ica-archives-desktop"
	if *testMode {
		title += " — Test profile"
		instanceID += "-test"
	}
	if err := wails.Run(&options.App{
		Title: title, Width: 1280, Height: 820, MinWidth: 900, MinHeight: 620,
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 255},
		AssetServer:      &assetserver.Options{Assets: desktopAssets},
		Bind:             []interface{}{app},
		OnStartup: func(ctx context.Context) {
			app.mu.Lock()
			defer app.mu.Unlock()
			app.chooseLocalization = func() (string, error) {
				return wailsruntime.OpenFileDialog(ctx, wailsruntime.OpenDialogOptions{Title: "Choose your localization.json export", Filters: []wailsruntime.FileFilter{{DisplayName: "JSON export", Pattern: "*.json"}}})
			}
		},
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: instanceID},
	}); err != nil {
		log.Fatal(err)
	}
}
