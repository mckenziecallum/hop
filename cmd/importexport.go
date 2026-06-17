package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/mckenziecallum/hop/db"
	"github.com/spf13/cobra"
)

type ExportData struct {
	Profiles []ExportProfile `json:"profiles"`
	Links    []ExportLink    `json:"links"`
}

type ExportProfile struct {
	Name     string `json:"name"`
	Active   bool   `json:"active"`
	Priority int    `json:"priority"`
}

type ExportLink struct {
	Keyword string `json:"keyword"`
	URL     string `json:"url"`
	Profile string `json:"profile"`
}

func init() {
	exportCmd.Flags().String("profile", "", "export only this profile")
	exportCmd.Flags().String("db", db.DefaultDBPath(), "path to SQLite database")

	importCmd.Flags().String("profile", "", "override: import all links into this profile")
	importCmd.Flags().String("db", db.DefaultDBPath(), "path to SQLite database")

	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(importCmd)
}

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export links to JSON (stdout)",
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, _ := cmd.Flags().GetString("db")
		profileFilter, _ := cmd.Flags().GetString("profile")

		if err := db.Open(dbPath); err != nil {
			return err
		}
		defer db.Close()

		profiles, err := db.GetProfiles()
		if err != nil {
			return err
		}

		links, err := db.ListLinks(profileFilter)
		if err != nil {
			return err
		}

		data := ExportData{}
		for _, p := range profiles {
			if profileFilter != "" && p.Name != profileFilter {
				continue
			}
			data.Profiles = append(data.Profiles, ExportProfile{Name: p.Name, Active: p.Active, Priority: p.Priority})
		}
		for _, l := range links {
			data.Links = append(data.Links, ExportLink{Keyword: l.Keyword, URL: l.URL, Profile: l.Profile})
		}

		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	},
}

var importCmd = &cobra.Command{
	Use:   "import <file>",
	Short: "Import links from a JSON file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, _ := cmd.Flags().GetString("db")
		profileOverride, _ := cmd.Flags().GetString("profile")

		if err := db.Open(dbPath); err != nil {
			return err
		}
		defer db.Close()

		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer f.Close()

		var data ExportData
		if err := json.NewDecoder(f).Decode(&data); err != nil {
			return fmt.Errorf("parsing import file: %w", err)
		}

		// If no --profile override and file has multiple profiles, confirm
		if profileOverride == "" && len(data.Profiles) > 1 {
			names := make([]string, 0, len(data.Profiles))
			for _, p := range data.Profiles {
				names = append(names, p.Name)
			}
			fmt.Printf("Found links across %d profiles: %s\nImport all? [y/N]: ", len(data.Profiles), strings.Join(names, ", "))
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				fmt.Println("Aborted. Re-run with --profile to import a specific profile.")
				return nil
			}
		}

		// Create profiles
		for _, p := range data.Profiles {
			existing, _ := db.GetProfileByName(p.Name)
			if existing == nil {
				db.CreateProfile(p.Name, p.Priority)
			}
		}

		// Import links
		imported := 0
		for _, l := range data.Links {
			targetProfile := l.Profile
			if profileOverride != "" {
				targetProfile = profileOverride
			}

			profile, err := db.GetProfileByName(targetProfile)
			if err != nil {
				return err
			}
			if profile == nil {
				profile, err = db.CreateProfile(targetProfile, 0)
				if err != nil {
					return err
				}
			}

			_, err = db.CreateLink(l.Keyword, l.URL, profile.ID)
			if err != nil {
				fmt.Fprintf(os.Stderr, "skipping %s (profile: %s): %v\n", l.Keyword, targetProfile, err)
				continue
			}
			imported++
		}

		fmt.Printf("Imported %d link(s)\n", imported)
		return nil
	},
}
