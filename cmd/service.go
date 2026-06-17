package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(updateCmd)
}

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the hop service",
	RunE: func(cmd *cobra.Command, args []string) error {
		if runtime.GOOS != "darwin" {
			return fmt.Errorf("auto-start only supported on macOS. Run 'hop serve' directly or use systemd")
		}
		home, _ := os.UserHomeDir()
		plistPath := filepath.Join(home, "Library", "LaunchAgents", "dev.hop.plist")
		out, err := exec.Command("launchctl", "load", plistPath).CombinedOutput()
		if err != nil {
			return fmt.Errorf("launchctl load: %s %w", string(out), err)
		}
		fmt.Println("✓ hop service started")
		return nil
	},
}

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the hop service",
	RunE: func(cmd *cobra.Command, args []string) error {
		if runtime.GOOS != "darwin" {
			return fmt.Errorf("auto-start only supported on macOS. Kill the hop process directly or use systemctl")
		}
		home, _ := os.UserHomeDir()
		plistPath := filepath.Join(home, "Library", "LaunchAgents", "dev.hop.plist")
		out, err := exec.Command("launchctl", "unload", plistPath).CombinedOutput()
		if err != nil {
			return fmt.Errorf("launchctl unload: %s %w", string(out), err)
		}
		fmt.Println("✓ hop service stopped")
		return nil
	},
}

type ghRelease struct {
	TagName string    `json:"tag_name"`
	Assets  []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update hop to the latest version",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Checking for updates...")

		resp, err := http.Get("https://api.github.com/repos/mckenziecallum/hop/releases/latest")
		if err != nil {
			return fmt.Errorf("checking releases: %w", err)
		}
		defer resp.Body.Close()

		var release ghRelease
		if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
			return fmt.Errorf("parsing release info: %w", err)
		}

		if release.TagName == "v"+Version || release.TagName == Version {
			fmt.Printf("Already up to date (%s)\n", Version)
			return nil
		}

		fmt.Printf("New version available: %s (current: %s)\n", release.TagName, Version)

		// Find the right asset
		osName := runtime.GOOS
		arch := runtime.GOARCH
		suffix := fmt.Sprintf("%s_%s", osName, arch)

		var downloadURL string
		for _, asset := range release.Assets {
			if strings.Contains(asset.Name, suffix) && !strings.HasSuffix(asset.Name, ".sha256") {
				downloadURL = asset.BrowserDownloadURL
				break
			}
		}

		if downloadURL == "" {
			return fmt.Errorf("no binary found for %s/%s in release %s", osName, arch, release.TagName)
		}

		fmt.Printf("Downloading %s...\n", downloadURL)
		binResp, err := http.Get(downloadURL)
		if err != nil {
			return fmt.Errorf("downloading binary: %w", err)
		}
		defer binResp.Body.Close()

		// Write to temp file
		execPath, _ := os.Executable()
		tmpPath := execPath + ".new"
		f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			return fmt.Errorf("creating temp file: %w", err)
		}
		if _, err := io.Copy(f, binResp.Body); err != nil {
			f.Close()
			os.Remove(tmpPath)
			return fmt.Errorf("writing binary: %w", err)
		}
		f.Close()

		// Replace current binary
		if err := os.Rename(tmpPath, execPath); err != nil {
			os.Remove(tmpPath)
			return fmt.Errorf("replacing binary: %w", err)
		}

		fmt.Printf("✓ Updated to %s\n", release.TagName)

		// Restart service if on macOS
		if runtime.GOOS == "darwin" {
			home, _ := os.UserHomeDir()
			plistPath := filepath.Join(home, "Library", "LaunchAgents", "dev.hop.plist")
			exec.Command("launchctl", "unload", plistPath).Run()
			exec.Command("launchctl", "load", plistPath).Run()
			fmt.Println("✓ Service restarted")
		}

		return nil
	},
}
