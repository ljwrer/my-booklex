package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"strings"

	booklexapp "github.com/ljwrer/my-booklex/internal/app"
	"github.com/ljwrer/my-booklex/internal/database"
	"github.com/ljwrer/my-booklex/internal/nlp"
	"github.com/ljwrer/my-booklex/internal/services"
	"github.com/ljwrer/my-booklex/internal/tts"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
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
	lookupService := services.NewLookupService(runner, bookService, knownWordService)
	settingsService := services.NewSettingsService(db)
	speechSynth := tts.NewSynthesizer(ttsDataDir())
	defer speechSynth.Close()
	appService := booklexapp.NewAppService(bookService, analyzerService, knownWordService, speechSynth)
	lookupController := booklexapp.NewLookupController(lookupService, settingsService)

	wailsApp := application.New(application.Options{
		Name:        "My BookLex",
		Description: "Analyze English vocabulary in books by CEFR level.",
		Services: []application.Service{
			application.NewService(appService),
			application.NewService(lookupController),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	mainWindow := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "My BookLex",
		Width:            1200,
		Height:           800,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})
	// The hidden lookup window keeps the app alive after the main window is
	// closed, so explicitly quit when the main window closes.
	mainWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		go wailsApp.Quit()
	})

	// Floating selection-lookup popup, hidden until the global shortcut fires.
	lookupWindow := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             booklexapp.LookupWindowName,
		Title:            "My BookLex",
		Width:            booklexapp.LookupWindowWidth,
		Height:           booklexapp.LookupWindowHeight,
		AlwaysOnTop:      true,
		DisableResize:    true,
		HideOnFocusLost:  true,
		Hidden:           true,
		URL:              "/#/lookup",
		BackgroundColour: application.NewRGB(6, 7, 15),
	})
	lookupWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		lookupWindow.Hide()
	})

	wailsApp.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		lookupController.RegisterShortcut()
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
// Windows builds keep both in nlp/ next to the executable; packaged macOS
// builds keep them in Contents/Resources/nlp of the app bundle. Development
// builds fall back to the project directory's nlp/.venv.
func nlpPaths() (pythonPath, scriptPath string) {
	baseDir := "."
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		baseDir = filepath.Dir(exe)
	}

	nlpRoots := []string{
		filepath.Join(baseDir, "nlp"),
		filepath.Join(baseDir, "..", "Resources", "nlp"),
		filepath.Join("nlp"),
	}

	scriptPath = filepath.Join("nlp", "main.py")
	for _, root := range nlpRoots {
		candidate := filepath.Join(root, "main.py")
		if _, err := os.Stat(candidate); err == nil {
			scriptPath = candidate
			break
		}
	}

	if path := os.Getenv("MY_BOOKLEX_PYTHON"); path != "" {
		return path, scriptPath
	}

	pythonPath = filepath.Join("nlp", ".venv", "bin", "python")
	for _, root := range nlpRoots {
		for _, candidate := range []string{
			filepath.Join(root, "python", "python.exe"),
			filepath.Join(root, "python", "bin", "python3"),
			filepath.Join(root, ".venv", "Scripts", "python.exe"),
			filepath.Join(root, ".venv", "bin", "python"),
		} {
			if _, err := os.Stat(candidate); err == nil {
				return candidate, scriptPath
			}
		}
	}
	return pythonPath, scriptPath
}

// ttsDataDir locates the bundled Kokoro TTS model directory. Packaged Windows
// builds keep it in nlp/data/tts next to the executable; packaged macOS builds
// keep it in Contents/Resources/nlp/data/tts. Development builds use the
// project directory's nlp/data/tts.
func ttsDataDir() string {
	if dir := os.Getenv("MY_BOOKLEX_TTS_DIR"); dir != "" {
		return dir
	}

	baseDir := "."
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		baseDir = filepath.Dir(exe)
	}

	candidates := []string{
		filepath.Join(baseDir, "nlp", "data", "tts"),
		filepath.Join(baseDir, "..", "Resources", "nlp", "data", "tts"),
		filepath.Join("nlp", "data", "tts"),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(filepath.Join(candidate, "kokoro-int8-en-v0_19", "model.int8.onnx")); err == nil {
			return candidate
		}
	}
	// Local-only builds may ship a tts-path file pointing to the project's
	// TTS assets instead of copying them into the bundle.
	for _, pointer := range []string{
		filepath.Join(baseDir, "..", "Resources", "nlp", "data", "tts-path"),
		filepath.Join(baseDir, "nlp", "data", "tts-path"),
	} {
		if data, err := os.ReadFile(pointer); err == nil {
			if dir := strings.TrimSpace(string(data)); dir != "" {
				if _, err := os.Stat(filepath.Join(dir, "kokoro-int8-en-v0_19", "model.int8.onnx")); err == nil {
					return dir
				}
			}
		}
	}
	return candidates[len(candidates)-1]
}
