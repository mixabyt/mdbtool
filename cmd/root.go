/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "mdbtool",
	Short: "CLI для керування та бекапу баз MariaDB/MySQL",
	Long: `mdbtool — консольний інструмент для роботи з MariaDB/MySQL.

Можливості:
  - зберегти параметри підключення у конфіг (init);
  - вибрати робочу базу (use) і подивитися поточну (status);
  - бекап і відновлення окремих таблиць (table backup/restore);
  - бекап і відновлення цілих баз у .sql / .sql.gz (db backup/restore).`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
}
