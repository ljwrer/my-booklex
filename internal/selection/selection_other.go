//go:build !darwin || !cgo

package selection

func Available() bool { return false }

func IsTrusted() bool { return false }

func PromptTrust() bool { return false }

func SelectedTextAX() (string, error) { return "", ErrUnsupported }

func SelectedTextViaCopy() (string, error) { return "", ErrUnsupported }

func SelectedText() (string, error) { return "", ErrUnsupported }

func OpenAccessibilitySettings() {}

func Cursor() (CursorInfo, bool) { return CursorInfo{}, false }

func StartMonitor(callback func()) bool { return false }

func StopMonitor() {}
