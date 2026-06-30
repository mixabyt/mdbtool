package cmd

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"mdbtool/internal/config"
	"mdbtool/internal/db"
	"mdbtool/internal/helper"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var tableRestoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Відновити таблицю з бекапу",
	Long: `Показує інтерактивний список бекапів таблиці (table_РРРРММДД_ГГХВСС)
і відновлює дані з обраного. За замовчуванням бекап-таблиця видаляється
після відновлення; прапорець --save лишає її.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		save, err := cmd.Flags().GetBool("save")
		if err != nil {
			return err
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		state, err := config.LoadState()
		if err != nil {
			return err
		}
		schema := state.CurrentDatabase

		database, err := db.Init(cfg)
		if err != nil {
			return err
		}
		defer database.Close()

		tableName := args[0]

		backups, err := db.ListBackups(database, schema, tableName)
		if err != nil {
			return err
		}
		if len(backups) == 0 {
			return fmt.Errorf("бекапів для таблиці %s не знайдено", tableName)
		}

		backup, err := selectFromList(fmt.Sprintf("Вибери бекап для відновлення «%s»", tableName), backups)
		if err != nil {
			if errors.Is(err, errSelectionAborted) {
				return nil
			}
			return err
		}

		ok, err := db.TableExists(database, schema, tableName)
		if err != nil {
			return err
		}

		if ok {
			reader := bufio.NewScanner(os.Stdin)
			prompt := fmt.Sprintf("Це перезапише дані таблиці %s бекапом %s. Продовжити? (y/N)", tableName, backup)
			if answer := helper.Ask(reader, prompt, "N"); !strings.EqualFold(answer, "y") {
				fmt.Println("Скасовано.")
				return nil
			}
			if err := replaceTableData(database, schema, tableName, backup); err != nil {
				return err
			}
		} else {
			if err := createTableFromBackup(database, schema, tableName, backup); err != nil {
				return err
			}
		}

		fmt.Printf("Таблицю %s відновлено з бекапу %s\n", tableName, backup)

		if !save {
			dropQ := fmt.Sprintf("DROP TABLE `%s`.`%s`", schema, backup)
			if _, err := database.Exec(dropQ); err != nil {
				return err
			}
			fmt.Printf("Бекап %s видалено\n", backup)
		}

		return nil
	},
}

// replaceTableData замінює дані наявної таблиці вмістом бекапу в межах транзакції.
func replaceTableData(database *sql.DB, schema, target, backup string) error {
	tx, err := database.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	deleteQ := fmt.Sprintf("DELETE FROM `%s`.`%s`", schema, target)
	if _, err := tx.Exec(deleteQ); err != nil {
		return err
	}
	insertQ := fmt.Sprintf("INSERT INTO `%s`.`%s` SELECT * FROM `%s`.`%s`", schema, target, schema, backup)
	if _, err := tx.Exec(insertQ); err != nil {
		return err
	}
	return tx.Commit()
}

func createTableFromBackup(database *sql.DB, schema, target, backup string) error {
	createQ := fmt.Sprintf("CREATE TABLE `%s`.`%s` LIKE `%s`.`%s`", schema, target, schema, backup)
	if _, err := database.Exec(createQ); err != nil {
		return err
	}
	insertQ := fmt.Sprintf("INSERT INTO `%s`.`%s` SELECT * FROM `%s`.`%s`", schema, target, schema, backup)
	_, err := database.Exec(insertQ)
	return err
}

func init() {
	tableCmd.AddCommand(tableRestoreCmd)
	tableRestoreCmd.Flags().BoolP("save", "s", false, "не видаляти бекап-таблицю після відновлення")
}
