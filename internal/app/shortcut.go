package app

import (
	"fmt"
	"strings"
)

// DefaultLookupShortcut is used when the user has not customized the shortcut.
// Option+A is easy to press with one hand and avoids the default Apple Books
// shortcuts.
const DefaultLookupShortcut = "Option+A"

// shortcutModifierOrder is the macOS display order: ⌃ ⌥ ⇧ ⌘.
var shortcutModifierOrder = []string{"Ctrl", "Option", "Shift", "Cmd"}

var shortcutModifierSymbols = map[string]string{
	"Ctrl":   "⌃",
	"Option": "⌥",
	"Shift":  "⇧",
	"Cmd":    "⌘",
}

var shortcutModifierAliases = map[string]string{
	"cmd":       "Cmd",
	"command":   "Cmd",
	"meta":      "Cmd",
	"super":     "Cmd",
	"cmdorctrl": "Cmd",
	"ctrl":      "Ctrl",
	"control":   "Ctrl",
	"alt":       "Option",
	"option":    "Option",
	"opt":       "Option",
	"shift":     "Shift",
}

// normalizeShortcut validates an accelerator and returns its canonical form,
// e.g. "Option+Shift+D". It requires at least one of Cmd, Option, or Ctrl so
// the shortcut cannot hijack plain typing.
func normalizeShortcut(accelerator string) (string, error) {
	parts := strings.Split(strings.TrimSpace(accelerator), "+")
	if len(parts) < 2 {
		return "", fmt.Errorf("快捷键需要包含修饰键和主键")
	}

	modifiers := make(map[string]bool)
	var key string
	for i, raw := range parts {
		part := strings.TrimSpace(raw)
		if part == "" {
			return "", fmt.Errorf("快捷键格式无效")
		}
		if i == len(parts)-1 {
			normalizedKey, err := normalizeShortcutKey(part)
			if err != nil {
				return "", err
			}
			key = normalizedKey
			continue
		}
		modifier, ok := shortcutModifierAliases[strings.ToLower(part)]
		if !ok {
			return "", fmt.Errorf("不支持的修饰键 %q", part)
		}
		modifiers[modifier] = true
	}

	if key == "" {
		return "", fmt.Errorf("缺少主键")
	}
	if !modifiers["Cmd"] && !modifiers["Option"] && !modifiers["Ctrl"] {
		return "", fmt.Errorf("快捷键至少需要包含 ⌘、⌥ 或 ⌃ 之一")
	}

	ordered := make([]string, 0, len(modifiers)+1)
	for _, modifier := range shortcutModifierOrder {
		if modifiers[modifier] {
			ordered = append(ordered, modifier)
		}
	}
	ordered = append(ordered, key)
	return strings.Join(ordered, "+"), nil
}

func normalizeShortcutKey(raw string) (string, error) {
	upper := strings.ToUpper(strings.TrimSpace(raw))
	if len(upper) == 1 {
		r := upper[0]
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return string(r), nil
		}
	}
	if strings.HasPrefix(upper, "F") {
		var n int
		if _, err := fmt.Sscanf(upper, "F%d", &n); err == nil && n >= 1 && n <= 12 && fmt.Sprintf("F%d", n) == upper {
			return upper, nil
		}
	}
	return "", fmt.Errorf("不支持的主键 %q（支持字母、数字和 F1–F12）", raw)
}

// shortcutLabel formats a canonical accelerator for display, e.g. "⌥⇧D".
func shortcutLabel(accelerator string) string {
	parts := strings.Split(accelerator, "+")
	if len(parts) == 0 {
		return accelerator
	}
	var b strings.Builder
	for i, part := range parts {
		if i == len(parts)-1 {
			b.WriteString(strings.ToUpper(part))
			continue
		}
		if symbol, ok := shortcutModifierSymbols[part]; ok {
			b.WriteString(symbol)
		} else {
			b.WriteString(part)
		}
	}
	return b.String()
}
