package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mckenziecallum/hop/db"
	"github.com/spf13/cobra"
)

func init() {
	addCmd.Flags().String("profile", "default", "profile to add the link to")
	addCmd.Flags().String("db", db.DefaultDBPath(), "path to SQLite database")

	rmCmd.Flags().String("profile", "", "profile to remove from (empty = all profiles)")
	rmCmd.Flags().String("db", db.DefaultDBPath(), "path to SQLite database")

	listCmd.Flags().String("profile", "", "filter by profile")
	listCmd.Flags().String("db", db.DefaultDBPath(), "path to SQLite database")

	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(rmCmd)
	rootCmd.AddCommand(listCmd)
}

var addCmd = &cobra.Command{
	Use:   "add <keyword> <url>",
	Short: "Add a link",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, _ := cmd.Flags().GetString("db")
		profile, _ := cmd.Flags().GetString("profile")

		if err := db.Open(dbPath); err != nil {
			return err
		}
		defer db.Close()

		p, err := db.GetProfileByName(profile)
		if err != nil {
			return err
		}
		if p == nil {
			return fmt.Errorf("profile %q not found", profile)
		}

		link, err := db.CreateLink(args[0], args[1], p.ID)
		if err != nil {
			return err
		}
		fmt.Printf("Added: %s → %s (profile: %s)\n", link.Keyword, link.URL, profile)
		return nil
	},
}

var rmCmd = &cobra.Command{
	Use:   "rm <keyword>",
	Short: "Remove a link",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, _ := cmd.Flags().GetString("db")
		profile, _ := cmd.Flags().GetString("profile")

		if err := db.Open(dbPath); err != nil {
			return err
		}
		defer db.Close()

		keyword := args[0]
		links, err := db.ListLinks(profile)
		if err != nil {
			return err
		}

		removed := 0
		for _, l := range links {
			if l.Keyword == keyword {
				if err := db.DeleteLink(l.ID); err != nil {
					return err
				}
				removed++
			}
		}

		if removed == 0 {
			return fmt.Errorf("no link found for %q", keyword)
		}
		fmt.Printf("Removed %d link(s) for %q\n", removed, keyword)
		return nil
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all links",
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, _ := cmd.Flags().GetString("db")
		profile, _ := cmd.Flags().GetString("profile")

		if err := db.Open(dbPath); err != nil {
			return err
		}
		defer db.Close()

		links, err := db.ListLinks(profile)
		if err != nil {
			return err
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "KEYWORD\tURL\tPROFILE")
		for _, l := range links {
			fmt.Fprintf(w, "%s\t%s\t%s\n", l.Keyword, l.URL, l.Profile)
		}
		return w.Flush()
	},
}
