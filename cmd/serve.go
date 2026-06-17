package cmd

import (
	"fmt"
	"log"

	"github.com/mckenziecallum/hop/db"
	"github.com/mckenziecallum/hop/server"
	"github.com/spf13/cobra"
)

var servePort int
var serveDBPath string

func init() {
	serveCmd.Flags().IntVarP(&servePort, "port", "p", 8111, "port to listen on")
	serveCmd.Flags().StringVar(&serveDBPath, "db", db.DefaultDBPath(), "path to SQLite database")
	rootCmd.AddCommand(serveCmd)
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the hop HTTP server",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := db.Open(serveDBPath); err != nil {
			return err
		}
		defer db.Close()

		addr := fmt.Sprintf(":%d", servePort)
		log.Printf("hop server listening on http://localhost%s", addr)
		return server.Start(addr)
	},
}
