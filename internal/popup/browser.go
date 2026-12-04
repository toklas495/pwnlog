package popup

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// openBrowser prefers a Chromium-family --app window (own profile, so no
// extensions can see the page), then falls back to the default browser.
// PWNLOG_BROWSER overrides the binary.
func openBrowser(url string) {
	cands := chromiumCandidates()
	if b := os.Getenv("PWNLOG_BROWSER"); b != "" {
		cands = []string{b}
	}
	for _, bin := range cands {
		path, err := exec.LookPath(bin)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, "--app="+url, "--window-size=640,280",
			"--no-first-run", "--no-default-browser-check", "--user-data-dir="+profileDir())
		if cmd.Start() == nil {
			go cmd.Wait()
			return
		}
	}
	openDefault(url)
}

func chromiumCandidates() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	case "windows":
		var out []string
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
			base := os.Getenv(env)
			if base == "" {
				continue
			}
			out = append(out,
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(base, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"))
		}
		return append(out, "chrome", "msedge", "brave")
	}
	return []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
		"brave-browser", "microsoft-edge", "microsoft-edge-stable"}
}

func profileDir() string {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "pwnlog", "popup-profile")
}

func openDefault(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}
