package cmd

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"mdbtool/internal/config"
	"mdbtool/internal/db"
	"mdbtool/internal/helper"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

var dbRestoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Відновити базу з .sql або .sql.gz файлу",
	Long: `Відновлює базу з дампу, вказаного у --file (обов'язковий).
Файли .gz розпаковуються на льоту. Якщо цільової бази немає — вона
створюється. Наявні таблиці перезаписуються (після підтвердження).`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := cmd.Flags().GetString("file")
		if err != nil {
			return err
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		database, err := db.Init(cfg)
		if err != nil {
			return err
		}
		defer database.Close()

		dbName := args[0]

		// відкриваємо бекап; .gz розпаковуємо на льоту
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		var reader io.Reader = f
		if strings.HasSuffix(strings.ToLower(path), ".gz") {
			gz, err := gzip.NewReader(f)
			if err != nil {
				return err
			}
			defer gz.Close()
			reader = gz
		}

		// створюємо базу, якщо її ще нема
		ok, err := db.DatabaseExists(database, dbName)
		if err != nil {
			return err
		}
		if !ok {
			if _, err := database.Exec(fmt.Sprintf("CREATE DATABASE `%s`", dbName)); err != nil {
				return err
			}
		}

		// підтвердження — відновлення перезапише наявні таблиці
		stdin := bufio.NewScanner(os.Stdin)
		prompt := fmt.Sprintf("Це відновить базу %s з %s і перезапише наявні таблиці. Продовжити? (y/N)", dbName, path)
		if answer := helper.Ask(stdin, prompt, "N"); !strings.EqualFold(answer, "y") {
			fmt.Println("Скасовано.")
			return nil
		}

		// великі рядки (напр. таблиця cache) перевищують типовий серверний ліміт 16M;
		// піднімаємо його, щоб дамп із --max-allowed-packet=1G відновився.
		// New-connection only — клієнт mysql нижче під'єднується після цього.
		if _, err := database.Exec("SET GLOBAL max_allowed_packet = 1073741824"); err != nil {
			fmt.Fprintf(os.Stderr, "попередження: не вдалося підняти max_allowed_packet (%v); великі рядки можуть не відновитися\n", err)
		}

		mysqlArgs := []string{
			"--default-character-set=utf8mb4",
			"--max-allowed-packet=1G",
			fmt.Sprintf("--host=%s", cfg.Host),
			fmt.Sprintf("--port=%s", cfg.Port),
			fmt.Sprintf("--user=%s", cfg.UserName),
			dbName,
		}
		command := exec.Command("mysql", mysqlArgs...)
		command.Env = append(os.Environ(), "MYSQL_PWD="+cfg.Password)
		command.Stdin = reader     // вміст дампу йде у mysql
		command.Stderr = os.Stderr // помилки клієнта видно одразу
		if err := command.Run(); err != nil {
			return fmt.Errorf("mysql впав: %w", err)
		}

		fmt.Printf("Базу %s відновлено з %s\n", dbName, path)
		return nil
	},
}

func init() {
	dbCmd.AddCommand(dbRestoreCmd)
	dbRestoreCmd.Flags().StringP("file", "f", "", "шлях до бекапу (.sql або .sql.gz)")
	dbRestoreCmd.MarkFlagRequired("file")
}
