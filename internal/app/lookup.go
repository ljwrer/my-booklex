package app

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ljwrer/my-booklex/internal/models"
	"github.com/ljwrer/my-booklex/internal/selection"
	"github.com/ljwrer/my-booklex/internal/services"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	// LookupWindowName is the Wails window name of the floating lookup popup.
	LookupWindowName = "lookup"
	// LookupWindowWidth and LookupWindowHeight are the fixed popup size.
	LookupWindowWidth  = 440
	LookupWindowHeight = 580
	lookupEventName    = "lookup:state"
)

// LookupController handles the global selection-lookup shortcut and drives the
// floating lookup window. It is registered as a Wails service so the popup can
// read the latest state and hide itself.
type LookupController struct {
	lookup   *services.LookupService
	settings *services.SettingsService

	mu    sync.Mutex
	seq   uint64
	state *models.LookupState

	shortcutMu  sync.Mutex
	shortcut    string
	registered  bool
	shortcutErr string
}

func NewLookupController(lookup *services.LookupService, settings *services.SettingsService) *LookupController {
	return &LookupController{lookup: lookup, settings: settings}
}

// RegisterShortcut registers the configured global shortcut. It must be called
// after the application has started so OS-level conflicts are reported
// synchronously.
func (c *LookupController) RegisterShortcut() {
	if !selection.Available() {
		return
	}
	shortcut := DefaultLookupShortcut
	if stored, err := c.settings.GetLookupShortcut(); err != nil {
		log.Printf("read lookup shortcut setting: %v", err)
	} else if stored != "" {
		if normalized, err := normalizeShortcut(stored); err == nil {
			shortcut = normalized
		}
	}
	if err := c.registerShortcut(shortcut); err != nil {
		log.Printf("register global lookup shortcut %q: %v", shortcut, err)
	}
}

func (c *LookupController) registerShortcut(accelerator string) error {
	app := application.Get()
	if app == nil {
		return errors.New("application is not initialized")
	}
	err := app.GlobalShortcut.Register(accelerator, c.HandleHotkey)
	c.shortcutMu.Lock()
	defer c.shortcutMu.Unlock()
	c.shortcut = accelerator
	if err != nil {
		c.registered = false
		c.shortcutErr = err.Error()
		return err
	}
	c.registered = true
	c.shortcutErr = ""
	return nil
}

// SetShortcut changes the global lookup shortcut, re-registers it with macOS,
// and persists it. If the new shortcut cannot be registered (for example it is
// already owned by another application), the previous shortcut stays active.
func (c *LookupController) SetShortcut(accelerator string) error {
	if !selection.Available() {
		return errors.New("UNSUPPORTED: selection lookup is only supported on macOS")
	}
	normalized, err := normalizeShortcut(accelerator)
	if err != nil {
		return fmt.Errorf("INVALID_INPUT: %v", err)
	}
	app := application.Get()
	if app == nil {
		return errors.New("application is not initialized")
	}

	c.shortcutMu.Lock()
	defer c.shortcutMu.Unlock()

	previous := c.shortcut
	previousRegistered := c.registered

	if normalized == previous && previousRegistered {
		return nil
	}
	if previousRegistered && previous != "" {
		_ = app.GlobalShortcut.Unregister(previous)
	}

	if err := app.GlobalShortcut.Register(normalized, c.HandleHotkey); err != nil {
		if previousRegistered && previous != "" {
			if restoreErr := app.GlobalShortcut.Register(previous, c.HandleHotkey); restoreErr == nil {
				c.shortcut = previous
				c.registered = true
				c.shortcutErr = ""
			} else {
				c.registered = false
				c.shortcutErr = restoreErr.Error()
			}
		} else {
			c.shortcut = normalized
			c.registered = false
			c.shortcutErr = err.Error()
		}
		return fmt.Errorf("SHORTCUT_UNAVAILABLE: 快捷键 %s 已被其它应用占用或无法注册，请换一个", shortcutLabel(normalized))
	}

	if err := c.settings.SetLookupShortcut(normalized); err != nil {
		c.shortcut = normalized
		c.registered = true
		c.shortcutErr = ""
		return fmt.Errorf("DATABASE_ERROR: %v", err)
	}
	c.shortcut = normalized
	c.registered = true
	c.shortcutErr = ""
	return nil
}

// HandleHotkey is called when the global lookup shortcut is pressed. It reads
// the selected text from the frontmost application and pushes the lookup
// result to the floating popup window.
func (c *LookupController) HandleHotkey() {
	app := application.Get()
	if app == nil {
		return
	}
	window, ok := app.Window.GetByName(LookupWindowName)
	if !ok || window == nil {
		return
	}

	if window.IsVisible() && window.IsFocused() {
		window.Hide()
		return
	}

	if !selection.IsTrusted() {
		selection.PromptTrust()
		c.showState(window, models.LookupState{
			Kind:    "permission",
			Message: "Accessibility permission is required to read the selected text.",
		})
		return
	}

	text, err := selection.SelectedText()
	if err != nil {
		c.showState(window, models.LookupState{
			Kind:      "error",
			ErrorCode: "SELECTION_ERROR",
			Message:   err.Error(),
		})
		return
	}

	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		c.showState(window, models.LookupState{
			Kind:      "error",
			ErrorCode: "NO_SELECTION",
			Message:   "No text is selected.",
		})
		return
	}

	c.startLookup(window, trimmed)
}

func (c *LookupController) startLookup(window application.Window, text string) {
	displayText := text
	if utf8.RuneCountInString(displayText) > 80 {
		displayText = string([]rune(displayText)[:80]) + "…"
	}

	c.mu.Lock()
	c.seq++
	requestID := c.seq
	c.mu.Unlock()

	c.showState(window, models.LookupState{Kind: "loading", SelectedText: displayText})

	go func() {
		result, err := c.lookup.LookupSelection(text)

		c.mu.Lock()
		stale := c.seq != requestID
		c.mu.Unlock()
		if stale {
			return
		}

		state := models.LookupState{SelectedText: displayText}
		if err != nil {
			state.Kind = "error"
			var analysisErr *services.AnalysisError
			if errors.As(err, &analysisErr) {
				state.ErrorCode = analysisErr.Code
				state.Message = analysisErr.Message
			} else {
				state.ErrorCode = "INTERNAL_ERROR"
				state.Message = err.Error()
			}
		} else {
			state.Kind = "result"
			state.Result = result
		}
		c.publish(state)
	}()
}

func (c *LookupController) showState(window application.Window, state models.LookupState) {
	c.publish(state)
	positionLookupWindow(window)
	window.Show()
	window.Focus()
}

func (c *LookupController) publish(state models.LookupState) {
	c.mu.Lock()
	c.state = &state
	c.mu.Unlock()

	if app := application.Get(); app != nil {
		app.Event.Emit(lookupEventName, state)
	}
}

func positionLookupWindow(window application.Window) {
	cursor, ok := selection.Cursor()
	if !ok {
		return
	}
	const margin = 8
	const offset = 16

	x := cursor.X + offset
	y := cursor.Y + offset + 8
	if y+LookupWindowHeight+margin > cursor.ScreenY+cursor.ScreenH {
		y = cursor.Y - LookupWindowHeight - offset
	}
	if y < cursor.ScreenY+margin {
		y = cursor.ScreenY + margin
	}
	if x+LookupWindowWidth+margin > cursor.ScreenX+cursor.ScreenW {
		x = cursor.ScreenX + cursor.ScreenW - LookupWindowWidth - margin
	}
	if x < cursor.ScreenX+margin {
		x = cursor.ScreenX + margin
	}
	window.SetPosition(x, y)
}

// GetState returns the latest lookup state so a newly loaded popup can catch
// up on a state pushed before it subscribed to events.
func (c *LookupController) GetState() *models.LookupState {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state == nil {
		return nil
	}
	state := *c.state
	return &state
}

// Hide hides the floating lookup window.
func (c *LookupController) Hide() {
	app := application.Get()
	if app == nil {
		return
	}
	if window, ok := app.Window.GetByName(LookupWindowName); ok && window != nil {
		window.Hide()
	}
}

// GetSettings returns the selection lookup shortcut and permission status.
func (c *LookupController) GetSettings() *models.LookupSettings {
	c.shortcutMu.Lock()
	shortcut := c.shortcut
	registered := c.registered
	shortcutErr := c.shortcutErr
	c.shortcutMu.Unlock()
	if shortcut == "" {
		shortcut = DefaultLookupShortcut
	}
	return &models.LookupSettings{
		Supported:            selection.Available(),
		Shortcut:             shortcut,
		ShortcutLabel:        shortcutLabel(shortcut),
		ShortcutRegistered:   registered,
		ShortcutError:        shortcutErr,
		AccessibilityTrusted: selection.IsTrusted(),
	}
}

// RequestAccessibilityPermission asks macOS to show the Accessibility
// permission prompt and reports whether access is currently granted.
func (c *LookupController) RequestAccessibilityPermission() bool {
	if !selection.Available() {
		return false
	}
	return selection.PromptTrust()
}

// OpenAccessibilitySettings opens the macOS Accessibility privacy settings pane.
func (c *LookupController) OpenAccessibilitySettings() {
	selection.OpenAccessibilitySettings()
}
