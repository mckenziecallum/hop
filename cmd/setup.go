package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mckenziecallum/hop/db"
	"github.com/spf13/cobra"
)

var setupPort int

func init() {
	setupCmd.Flags().IntVarP(&setupPort, "port", "p", 8111, "port for the server")
	rootCmd.AddCommand(setupCmd)
}

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Set up hop on this machine (creates data dir, installs auto-start, configures browser)",
	RunE: func(cmd *cobra.Command, args []string) error {
		reader := bufio.NewReader(os.Stdin)
		home, _ := os.UserHomeDir()
		dataDir := filepath.Join(home, ".hop")

		// 1. Create data directory
		fmt.Printf("Creating %s...\n", dataDir)
		if err := os.MkdirAll(dataDir, 0755); err != nil {
			return err
		}

		// 2. Initialize DB
		dbPath := filepath.Join(dataDir, "data.db")
		if err := db.Open(dbPath); err != nil {
			return err
		}
		db.Close()
		fmt.Println("✓ Database initialized")

		// 3. Install LaunchAgent (macOS only)
		if runtime.GOOS == "darwin" {
			if err := installLaunchAgent(home, setupPort); err != nil {
				return err
			}
		} else {
			fmt.Println("\nℹ  Auto-start not configured (Linux). See README for systemd setup.")
		}

		// 4. Browser setup
		fmt.Print("\nSearch keyword [go]: ")
		keyword, _ := reader.ReadString('\n')
		keyword = strings.TrimSpace(keyword)
		if keyword == "" {
			keyword = "go"
		}

		searchURL := fmt.Sprintf("http://localhost:%d/s/%%s", setupPort)
		browsers := detectBrowsers()

		if len(browsers) > 0 {
			fmt.Println("\nDetected browsers:")
			for i, b := range browsers {
				fmt.Printf("  %d. %s\n", i+1, b.name)
			}
			fmt.Print("\nOpen settings for which browsers? (comma-separated numbers, or 'n' to skip): ")
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(answer)

			if answer != "n" && answer != "" {
				for _, ch := range strings.Split(answer, ",") {
					ch = strings.TrimSpace(ch)
					var idx int
					fmt.Sscanf(ch, "%d", &idx)
					if idx >= 1 && idx <= len(browsers) {
						openBrowserSettings(browsers[idx-1])
					}
				}
			}
		}

		fmt.Printf("\n🔍 Browser Search Engine Setup\n")
		fmt.Printf("   Keyword: %s\n", keyword)
		fmt.Printf("   URL:     %s\n\n", searchURL)
		fmt.Println("   Add a custom search engine in your browser with the above URL.")
		placeholder := "%s"
		fmt.Printf("   Use %s as the query placeholder.\n", placeholder)
		fmt.Println("")
		fmt.Println("✓ Setup complete! Run 'hop serve' or the service will start automatically.")
		return nil
	},
}

func installLaunchAgent(home string, port int) error {
	binPath, _ := os.Executable()
	if binPath == "" {
		binPath = "/usr/local/bin/hop"
	}

	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>dev.hop</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
        <string>serve</string>
        <string>--port</string>
        <string>%d</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>%s/.hop/hop.log</string>
    <key>StandardErrorPath</key>
    <string>%s/.hop/hop.log</string>
</dict>
</plist>`, binPath, port, home, home)

	agentDir := filepath.Join(home, "Library", "LaunchAgents")
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		return err
	}

	plistPath := filepath.Join(agentDir, "dev.hop.plist")
	if err := os.WriteFile(plistPath, []byte(plist), 0644); err != nil {
		return err
	}
	fmt.Printf("✓ LaunchAgent installed at %s\n", plistPath)

	// Load it
	exec.Command("launchctl", "load", plistPath).Run()
	fmt.Println("✓ Service started")
	return nil
}

type browser struct {
	name    string
	path    string
	settingsURL string
}

func detectBrowsers() []browser {
	var found []browser

	candidates := []browser{
		{name: "Google Chrome", path: "/Applications/Google Chrome.app", settingsURL: "chrome://settings/searchEngines"},
		{name: "Brave", path: "/Applications/Brave Browser.app", settingsURL: "brave://settings/searchEngines"},
		{name: "Arc", path: "/Applications/Arc.app", settingsURL: "arc://settings/searchEngines"},
		{name: "Firefox", path: "/Applications/Firefox.app", settingsURL: "about:preferences#search"},
		{name: "Microsoft Edge", path: "/Applications/Microsoft Edge.app", settingsURL: "edge://settings/searchEngines"},
		{name: "Safari", path: "/Applications/Safari.app", settingsURL: ""},
	}

	for _, c := range candidates {
		if _, err := os.Stat(c.path); err == nil {
			found = append(found, c)
		}
	}

	// Linux: check for binaries in PATH
	if runtime.GOOS == "linux" {
		linuxBrowsers := []browser{
			{name: "Google Chrome", path: "google-chrome", settingsURL: "chrome://settings/searchEngines"},
			{name: "Chromium", path: "chromium-browser", settingsURL: "chrome://settings/searchEngines"},
			{name: "Firefox", path: "firefox", settingsURL: "about:preferences#search"},
			{name: "Brave", path: "brave-browser", settingsURL: "brave://settings/searchEngines"},
		}
		for _, b := range linuxBrowsers {
			if _, err := exec.LookPath(b.path); err == nil {
				found = append(found, b)
			}
		}
	}

	return found
}

func openBrowserSettings(b browser) {
	if b.settingsURL == "" {
		fmt.Printf("  ℹ  %s: please configure search engines manually in Safari preferences\n", b.name)
		return
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", "-a", b.path, b.settingsURL)
	} else {
		cmd = exec.Command("xdg-open", b.settingsURL)
	}
	if err := cmd.Run(); err != nil {
		fmt.Printf("  ⚠  Could not open %s settings: %v\n", b.name, err)
	} else {
		fmt.Printf("  ✓ Opened %s settings\n", b.name)
	}
}
