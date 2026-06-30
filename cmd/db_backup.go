package cmd

import (
	"compress/gzip"
	"fmt"
	"io"
	"mdbtool/internal/config"
	"mdbtool/internal/db"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

var (
	dbbackupCmd = &cobra.Command{
		Use:   "backup",
		Short: "Зробити дамп бази у .sql / .sql.gz файл",
		Long: `Робить дамп бази (mysqldump) у файл <база>_РРРРММДД_ГГХВСС.<формат>.

Тека призначення: --out → BackupDir з конфігу → поточна тека.
Формат задається прапорцем --format: sql (типово) або gz.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := cmd.Flags().GetString("format")
			if err != nil {
				return err
			}
			outFlag, err := cmd.Flags().GetString("out")
			if err != nil {
				return err
			}
			var ext string
			switch format {
			case "sql":
				ext = "sql"
			case "gz":
				ext = "sql.gz"
			default:
				return fmt.Errorf("невідомий формат %q (доступні: sql, gz)", format)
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
			ok, err := db.DatabaseExists(database, dbName)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("Бази %s не знайдено", dbName)
			}

			// куди класти дамп: --out → BackupDir з конфігу → поточна тека
			outDir := outFlag
			if outDir == "" {
				outDir = cfg.BackupDir
			}
			if outDir == "" {
				outDir = "."
			}
			if err := os.MkdirAll(outDir, 0755); err != nil {
				return err
			}
			now := time.Now().Format("20060102_150405")
			outPath := filepath.Join(outDir, fmt.Sprintf("%s_%s.%s", dbName, now, ext))

			file, err := os.Create(outPath)
			if err != nil {
				return err
			}
			defer file.Close()

			// куди писати дамп: напряму у файл або через gzip
			var out io.Writer = file
			var gz *gzip.Writer
			if format == "gz" {
				gz = gzip.NewWriter(file)
				out = gz
			}

			mysqlArgs := []string{
				"--single-transaction",
				"--routines",
				"--triggers",
				"--default-character-set=utf8mb4",
				"--add-drop-table",
				"--max-allowed-packet=1G",
				fmt.Sprintf("--host=%s", cfg.Host),
				fmt.Sprintf("--port=%s", cfg.Port),
				fmt.Sprintf("--user=%s", cfg.UserName),
				dbName,
			}
			command := exec.Command("mysqldump", mysqlArgs...)
			command.Env = append(os.Environ(), "MYSQL_PWD="+cfg.Password)
			command.Stdout = out
			command.Stderr = os.Stderr
			if err := command.Run(); err != nil {
				os.Remove(outPath)
				return fmt.Errorf("mysqldump впав: %w", err)
			}

			// дописати gzip-футер до закриття файлу
			if gz != nil {
				if err := gz.Close(); err != nil {
					os.Remove(outPath)
					return err
				}
			}

			abs, _ := filepath.Abs(outPath)
			fmt.Printf("Бекап бази %s збережено: %s\n", dbName, abs)
			return nil
		},
	}
)

func init() {
	dbCmd.AddCommand(dbbackupCmd)
	dbbackupCmd.Flags().StringP("format", "f", "sql", "формат бекапу: sql або gz")
	dbbackupCmd.Flags().StringP("out", "o", "", "тека для бекапу (типово: BackupDir з конфігу або поточна)")
}
