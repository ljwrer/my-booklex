package app

import (
	"errors"
	"log"
	"strings"
	"sync"
	"time"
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

	// selectionDebounce gives the target application a moment to finish
	// updating its selection after the mouse button is released.
	selectionDebounce = 150 * time.Millisecond
	// selectionRepeatWindow suppresses duplicate triggers for the same text,
	// e.g. when a multi-click produces several mouse-up events.
	selectionRepeatWindow = 800 * time.Millisecond
)

// LookupController watches text selections in other applications and drives
// the floating lookup window. It is registered as a Wails service so the popup
// can read the latest state and hide itself.
type LookupController struct {
	lookup   *services.LookupService
	settings *services.SettingsService

	mu           sync.Mutex
	seq          uint64
	state        *models.LookupState
	enabled      bool
	lastAutoText string
	lastAutoAt   time.Time
}

func NewLookupController(lookup *services.LookupService, settings *services.SettingsService) *LookupController {
	return &LookupController{lookup: lookup, settings: settings}
}

// Init restores the automatic lookup setting and starts the global mouse
// monitor when enabled. It is called once the application has started.
func (c *LookupController) Init() {
	if !selection.Available() {
		return
	}
	enabled, err := c.settings.GetLookupAutoEnabled()
	if err != nil {
		log.Printf("read lookup auto setting: %v", err)
		return
	}
	c.mu.Lock()
	c.enabled = enabled
	c.mu.Unlock()
	if enabled {
		selection.StartMonitor(c.handleMouseUp)
	}
}

// SetEnabled turns automatic selection lookup on or off and persists the
// setting. When enabled without Accessibility permission, macOS is asked to
// show its permission prompt.
func (c *LookupController) SetEnabled(enabled bool) error {
	if !selection.Available() {
		return errors.New("UNSUPPORTED: selection lookup is only supported on macOS")
	}
	if err := c.settings.SetLookupAutoEnabled(enabled); err != nil {
		return errors.New("DATABASE_ERROR: " + err.Error())
	}

	c.mu.Lock()
	c.enabled = enabled
	if !enabled {
		c.lastAutoText = ""
	}
	c.mu.Unlock()

	if enabled {
		selection.StartMonitor(c.handleMouseUp)
		if !selection.IsTrusted() {
			selection.PromptTrust()
		}
	} else {
		selection.StopMonitor()
		c.Hide()
	}
	return nil
}

// handleMouseUp is called by the global mouse monitor when the left mouse
// button is released after a drag or double-click in another application. It
// waits briefly for the selection to settle, then looks up the selected text.
func (c *LookupController) handleMouseUp() {
	c.mu.Lock()
	enabled := c.enabled
	c.mu.Unlock()
	if !enabled || !selection.IsTrusted() {
		return
	}

	time.AfterFunc(selectionDebounce, func() {
		c.mu.Lock()
		enabled := c.enabled
		c.mu.Unlock()
		if !enabled || !selection.IsTrusted() {
			return
		}

		text, err := selection.SelectedText()
		if err != nil {
			return
		}
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			return
		}

		app := application.Get()
		if app == nil {
			return
		}
		window, ok := app.Window.GetByName(LookupWindowName)
		if !ok || window == nil {
			return
		}

		now := time.Now()
		c.mu.Lock()
		if trimmed == c.lastAutoText && now.Sub(c.lastAutoAt) < selectionRepeatWindow {
			c.mu.Unlock()
			return
		}
		c.lastAutoText = trimmed
		c.lastAutoAt = now
		c.mu.Unlock()

		c.startLookup(window, trimmed)
	})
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

// GetSettings returns whether automatic lookup is enabled and whether
// Accessibility permission is granted.
func (c *LookupController) GetSettings() *models.LookupSettings {
	c.mu.Lock()
	enabled := c.enabled
	c.mu.Unlock()
	return &models.LookupSettings{
		Supported:            selection.Available(),
		Enabled:              enabled,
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
