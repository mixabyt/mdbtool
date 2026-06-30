/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"mdbtool/internal/config"
	"mdbtool/internal/db"

	"github.com/spf13/cobra"
)

// useCmd represents the use command
var useCmd = &cobra.Command{
	Use:   "use",
	Short: "Вибрати робочу базу даних",
	Long: `Запам'ятовує базу, з якою працюватимуть інші команди (зберігає у state.yaml).

Без аргументу показує інтерактивний список доступних баз для вибору;
з аргументом одразу вибирає вказану базу (перевіривши, що вона існує).`,

	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		database, err := db.Init(cfg)
		if err != nil {
			return err
		}
		defer database.Close()

		var dbName string
		if len(args) == 1 {
			dbName = args[0]
			ok, err := db.DatabaseExists(database, dbName)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("бази даних з іменем %s не існує", dbName)
			}
		} else {
			names, err := db.ListDatabases(database)
			if err != nil {
				return err
			}
			if len(names) == 0 {
				return fmt.Errorf("на сервері немає доступних баз даних")
			}
			dbName, err = selectFromList("Вибери базу даних", names)
			if err != nil {
				if errors.Is(err, errSelectionAborted) {
					return nil
				}
				return err
			}
		}

		if err := config.SaveState(&config.State{CurrentDatabase: dbName}); err != nil {
			return err
		}

		fmt.Printf("БД %s вибрано!\n", dbName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(useCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// useCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// useCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
