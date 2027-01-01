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
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Only ship runtime assets, not design references or generated bindings.
//go:embed frontend/index.html frontend/styles.css frontend/app.js frontend/assets/logo.jpg frontend/assets/ambrose-island.webp frontend/assets/bangkok.jpg frontend/assets/berlin.jpg frontend/assets/waveform.svg frontend/assets/fonts/*.woff2
//go:embed frontend/assets/carpathian-mountains.jpg frontend/assets/chongqing.webp frontend/assets/colorado.webp frontend/assets/dartmoor.jpg
//go:embed frontend/assets/paris.jpeg frontend/assets/sapienza.jpg frontend/assets/marrakesh.webp frontend/assets/hokkaido.webp
//go:embed frontend/assets/hawkes-bay.webp frontend/assets/miami.webp frontend/assets/santa-fortuna.webp frontend/assets/mumbai.webp
//go:embed frontend/assets/whittleton-creek.webp frontend/assets/isle-of-sgail.webp frontend/assets/new-york.webp frontend/assets/haven-island.webp
//go:embed frontend/assets/dubai.webp frontend/assets/mendoza.webp frontend/assets/ica-facility.webp
//go:embed frontend/assets/himmelstein.webp frontend/assets/hantu-port.webp frontend/assets/siberia.webp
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
		Mac: &mac.Options{Preferences: &mac.Preferences{FullscreenEnabled: mac.Enabled}},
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
