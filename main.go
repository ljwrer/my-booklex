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

	pythonPath, scriptPath := nlpPaths()
	runner := nlp.NewRunner(pythonPath, scriptPath)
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

// nlpPaths locates the Python interpreter and the NLP entry script. Packaged
// builds keep both next to the executable (nlp/python on Windows); development
// builds fall back to the project directory's nlp/.venv.
func nlpPaths() (pythonPath, scriptPath string) {
	baseDir := "."
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		baseDir = filepath.Dir(exe)
	}

	scriptPath = filepath.Join("nlp", "main.py")
	for _, candidate := range []string{
		filepath.Join(baseDir, "nlp", "main.py"),
		filepath.Join("nlp", "main.py"),
	} {
		if _, err := os.Stat(candidate); err == nil {
			scriptPath = candidate
			break
		}
	}

	if path := os.Getenv("MY_BOOKLEX_PYTHON"); path != "" {
		return path, scriptPath
	}

	pythonPath = filepath.Join("nlp", ".venv", "bin", "python")
	for _, candidate := range []string{
		filepath.Join(baseDir, "nlp", "python", "python.exe"),
		filepath.Join(baseDir, "nlp", "python", "bin", "python3"),
		filepath.Join(baseDir, "nlp", ".venv", "Scripts", "python.exe"),
		filepath.Join(baseDir, "nlp", ".venv", "bin", "python"),
		filepath.Join("nlp", ".venv", "bin", "python"),
		filepath.Join("nlp", ".venv", "Scripts", "python.exe"),
	} {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, scriptPath
		}
	}
	return pythonPath, scriptPath
}
