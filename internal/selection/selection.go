// Package selection reads text selected in the frontmost application.
// Full support is available on macOS; other platforms return ErrUnsupported.
package selection

import "errors"

var (
	ErrUnsupported = errors.New("selection lookup is not supported on this platform")
	ErrNotTrusted  = errors.New("accessibility permission is required to read the selected text")
)

// CursorInfo describes the mouse cursor position and the bounds of the screen
// containing it. All coordinates use top-left-origin points, matching Wails
// window positioning on macOS.
type CursorInfo struct {
	X       int
	Y       int
	ScreenX int
	ScreenY int
	ScreenW int
	ScreenH int
}
