package bootstrap

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"

	"oneonone/internal/platform/sqlite"
	teambridge "oneonone/internal/team/adapters/wails"
	teamapp "oneonone/internal/team/application"
	teamstore "oneonone/internal/team/infrastructure/sqlite"
)

func Run(assets fs.FS) error {
	dataDir, err := dataDirectory()
	if err != nil {
		return err
	}
	db, err := sqlite.Open(filepath.Join(dataDir, "oneonone.sqlite"))
	if err != nil {
		return err
	}
	defer db.Close()

	directory := teamapp.NewDirectory(teamstore.NewRepository(db))
	service := teambridge.NewService(directory)
	app := application.New(application.Options{
		Name:     "OneOnOne",
		Services: []application.Service{application.NewService(service)},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(assets),
		},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "OneOnOne",
		Width:  1080,
		Height: 720,
		URL:    "/",
	})

	return app.Run()
}

func dataDirectory() (string, error) {
	var base string
	var err error
	if runtime.GOOS == "windows" {
		base = os.Getenv("LOCALAPPDATA")
		if !filepath.IsAbs(base) {
			return "", fmt.Errorf("LOCALAPPDATA must point to an absolute path")
		}
	} else {
		base, err = os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("resolve user data directory: %w", err)
		}
	}
	return filepath.Join(base, "OneOnOne"), nil
}
