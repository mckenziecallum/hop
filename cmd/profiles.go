package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mckenziecallum/hop/db"
	"github.com/spf13/cobra"
)

func init() {
	profilesCmd.Flags().String("db", db.DefaultDBPath(), "path to SQLite database")
	profileCreateCmd.Flags().String("db", db.DefaultDBPath(), "path to SQLite database")
	profileToggleCmd.Flags().String("db", db.DefaultDBPath(), "path to SQLite database")
	profileDeleteCmd.Flags().String("db", db.DefaultDBPath(), "path to SQLite database")

	profileCmd.AddCommand(profileCreateCmd)
	profileCmd.AddCommand(profileToggleCmd)
	profileCmd.AddCommand(profileDeleteCmd)

	rootCmd.AddCommand(profilesCmd)
	rootCmd.AddCommand(profileCmd)
}

var profilesCmd = &cobra.Command{
	Use:   "profiles",
	Short: "List all profiles",
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, _ := cmd.Flags().GetString("db")
		if err := db.Open(dbPath); err != nil {
			return err
		}
		defer db.Close()

		profiles, err := db.GetProfiles()
		if err != nil {
			return err
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tACTIVE\tPRIORITY")
		for _, p := range profiles {
			active := "✗"
			if p.Active {
				active = "✓"
			}
			fmt.Fprintf(w, "%s\t%s\t%d\n", p.Name, active, p.Priority)
		}
		return w.Flush()
	},
}

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "Manage profiles",
}

var profileCreateCmd = &cobra.Command{
	Use:   "create <name> [priority]",
	Short: "Create a new profile",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, _ := cmd.Flags().GetString("db")
		if err := db.Open(dbPath); err != nil {
			return err
		}
		defer db.Close()

		priority := 0
		if len(args) > 1 {
			fmt.Sscanf(args[1], "%d", &priority)
		}

		p, err := db.CreateProfile(args[0], priority)
		if err != nil {
			return err
		}
		fmt.Printf("Created profile %q (priority: %d)\n", p.Name, p.Priority)
		return nil
	},
}

var profileToggleCmd = &cobra.Command{
	Use:   "toggle <name>",
	Short: "Toggle a profile on/off",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, _ := cmd.Flags().GetString("db")
		if err := db.Open(dbPath); err != nil {
			return err
		}
		defer db.Close()

		if err := db.ToggleProfile(args[0]); err != nil {
			return err
		}
		fmt.Printf("Toggled profile %q\n", args[0])
		return nil
	},
}

var profileDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a profile",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, _ := cmd.Flags().GetString("db")
		if err := db.Open(dbPath); err != nil {
			return err
		}
		defer db.Close()

		if err := db.DeleteProfile(args[0]); err != nil {
			return err
		}
		fmt.Printf("Deleted profile %q\n", args[0])
		return nil
	},
}
