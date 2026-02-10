//go:build !windows

package lorca

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func messageBox(title, text string) bool {
	if runtime.GOOS == "linux" {
		err := exec.Command("zenity", "--question", "--title", title, "--text", text).Run()
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				return exitError.ExitCode() == 0
			}
		}
	} else if runtime.GOOS == "darwin" {
		// Escape backslashes and double quotes for AppleScript string literals
		escapedText := strings.ReplaceAll(strings.ReplaceAll(text, `\`, `\\`), `"`, `\"`)
		escapedTitle := strings.ReplaceAll(strings.ReplaceAll(title, `\`, `\\`), `"`, `\"`)
		script := fmt.Sprintf(`set T to button returned of `+
			`(display dialog "%s" with title "%s" buttons {"No", "Yes"} default button "Yes")`,
			escapedText, escapedTitle)
		out, err := exec.Command("osascript", "-e", script).Output()
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				return exitError.ExitCode() == 0
			}
		}
		return strings.TrimSpace(string(out)) == "Yes"
	}
	return false
}
