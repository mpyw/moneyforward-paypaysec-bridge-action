package manulife

import "os/exec"

// chromeAvailable reports whether a Chrome binary is on PATH, so the browser
// tests skip rather than fail where there is none.
//
//declscope:shared // script_test.go and card_test.go skip without it
func chromeAvailable() bool {
	for _, name := range []string{
		"google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if _, err := exec.LookPath(name); err == nil {
			return true
		}
	}
	return false
}
