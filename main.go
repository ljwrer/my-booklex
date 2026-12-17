package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	booklexapp "github.com/leijiawang/my-booklex/internal/app"
	"github.com/leijiawang/my-booklex/internal/database"
	"github.com/leijiawang/my-booklex/internal/nlp"
	"github.com/leijiawang/my-booklex/internal/services"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dbPath, err := databasePath()
	if err != nil {
		log.Fatalf("resolve database path: %v", err)
	}
	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	runner := nlp.NewRunner(pythonPath(), filepath.Join("nlp", "main.py"))
	defer runner.Close()

	bookService := services.NewBookService(db)
	knownWordService := services.NewKnownWordService(db)
	analyzerService := services.NewAnalyzerService(runner, bookService)
	appService := booklexapp.NewAppService(bookService, analyzerService, knownWordService)

	wailsApp := application.New(application.Options{
		Name:        "My BookLex",
		Description: "Analyze English vocabulary in books by CEFR level.",
		Services: []application.Service{
			application.NewService(appService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "My BookLex",
		Width:            1200,
		Height:           800,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}

func databasePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "my-booklex", "my-booklex.db"), nil
}

func pythonPath() string {
	if path := os.Getenv("MY_BOOKLEX_PYTHON"); path != "" {
		return path
	}
	return filepath.Join("nlp", ".venv", "bin", "python")
}
