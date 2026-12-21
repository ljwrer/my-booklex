//go:build darwin && cgo

package selection

/*
#cgo CFLAGS: -mmacosx-version-min=12.0 -x objective-c
#cgo LDFLAGS: -framework ApplicationServices -framework AppKit -framework CoreGraphics

#include <stdlib.h>

char *booklex_ax_selected_text(void);
char *booklex_copy_selected_text(void);
int booklex_ax_is_trusted(int prompt);
void booklex_open_accessibility_settings(void);
int booklex_cursor_and_screen(double *cursorX, double *cursorY,
                              double *screenX, double *screenY,
                              double *screenW, double *screenH);
int booklex_start_selection_monitor(void);
void booklex_stop_selection_monitor(void);

extern void booklexSelectionMonitorCallback(void);
*/
import "C"

import (
	"strings"
	"sync"
	"unsafe"
)

var (
	monitorMu       sync.Mutex
	monitorCallback func()
)

func Available() bool { return true }

func IsTrusted() bool { return C.booklex_ax_is_trusted(0) != 0 }

func PromptTrust() bool { return C.booklex_ax_is_trusted(1) != 0 }

// SelectedTextAX returns the text currently selected in the frontmost
// application via the Accessibility API. An empty string without an error
// means the app did not expose a selection through Accessibility.
func SelectedTextAX() (string, error) {
	if !IsTrusted() {
		return "", ErrNotTrusted
	}
	text := takeCString(C.booklex_ax_selected_text())
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	return text, nil
}

// SelectedTextViaCopy reads the selected text by synthesizing Cmd+C, reading
// the pasteboard, and restoring the previous clipboard contents. It is a
// fallback for apps that do not expose the selection via Accessibility.
func SelectedTextViaCopy() (string, error) {
	if !IsTrusted() {
		return "", ErrNotTrusted
	}
	text := takeCString(C.booklex_copy_selected_text())
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	return text, nil
}

// SelectedText returns the selected text of the frontmost application,
// preferring the Accessibility API and falling back to Cmd+C.
func SelectedText() (string, error) {
	text, err := SelectedTextAX()
	if err != nil || strings.TrimSpace(text) != "" {
		return text, err
	}
	return SelectedTextViaCopy()
}

func OpenAccessibilitySettings() { C.booklex_open_accessibility_settings() }

func Cursor() (CursorInfo, bool) {
	var cx, cy, sx, sy, sw, sh C.double
	if C.booklex_cursor_and_screen(&cx, &cy, &sx, &sy, &sw, &sh) == 0 {
		return CursorInfo{}, false
	}
	return CursorInfo{
		X:       int(cx),
		Y:       int(cy),
		ScreenX: int(sx),
		ScreenY: int(sy),
		ScreenW: int(sw),
		ScreenH: int(sh),
	}, true
}

// StartMonitor installs a global left-mouse-up monitor that invokes callback
// whenever the mouse is released while another application is frontmost. The
// callback runs on its own goroutine. Calling StartMonitor again replaces the
// callback without installing a second monitor. It reports whether the monitor
// is installed.
func StartMonitor(callback func()) bool {
	monitorMu.Lock()
	monitorCallback = callback
	monitorMu.Unlock()
	return C.booklex_start_selection_monitor() != 0
}

// StopMonitor removes the global mouse monitor installed by StartMonitor.
func StopMonitor() {
	monitorMu.Lock()
	monitorCallback = nil
	monitorMu.Unlock()
	C.booklex_stop_selection_monitor()
}

//export booklexSelectionMonitorCallback
func booklexSelectionMonitorCallback() {
	monitorMu.Lock()
	callback := monitorCallback
	monitorMu.Unlock()
	if callback != nil {
		go callback()
	}
}

func takeCString(ptr *C.char) string {
	if ptr == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(ptr))
	return C.GoString(ptr)
}
