package cmd

import (
	"fmt"
	"mdbtool/internal/config"
	"mdbtool/internal/db"
	"time"

	"github.com/spf13/cobra"
)

var (
	tableBackupCmd = &cobra.Command{
		Use:   "backup",
		Short: "Зробити бекап таблиці",
		Long: `Створює копію таблиці у поточній базі під іменем table_РРРРММДД_ГГХВСС
(структура через CREATE TABLE LIKE + копіювання даних).`,
		Args: cobra.ExactArgs(1),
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
			state, err := config.LoadState()
			if err != nil {
				return err
			}

			tableName := args[0]
			ok, err := db.TableExists(database, state.CurrentDatabase, tableName)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("Таблиці %s не знайдено", tableName)
			}

			schema := state.CurrentDatabase
			now := time.Now().Format("20060102_150405")
			backupTableName := fmt.Sprintf("%s_%s", tableName, now)
			createQ := fmt.Sprintf("CREATE TABLE `%s`.`%s` LIKE `%s`.`%s`", schema, backupTableName, schema, tableName)
			insertQ := fmt.Sprintf("INSERT INTO `%s`.`%s` SELECT * FROM `%s`.`%s`", schema, backupTableName, schema, tableName)
			_, err = database.Exec(createQ)
			if err != nil {
				return err
			}
			_, err = database.Exec(insertQ)
			if err != nil {
				return err
			}

			fmt.Printf("Бекап %s таблиці успішно створений: %s\n", tableName, backupTableName)

			return nil
		},
	}
)

func init() {
	tableCmd.AddCommand(tableBackupCmd)
}
