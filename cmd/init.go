/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"mdbtool/internal/config"
	"mdbtool/internal/helper"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Створити конфіг підключення до БД",
	Long: `Інтерактивно запитує параметри підключення (host, port, user, password)
та теку для бекапів і зберігає їх у конфіг.

Якщо конфіг уже існує — питає підтвердження перед перезаписом.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := &config.Config{}
		reader := bufio.NewScanner(os.Stdin)
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		configDir := filepath.Join(dir, config.ConfigDirName)
		configPath := filepath.Join(configDir, config.ConfigFileName)
		if _, err := os.Stat(configPath); err == nil {
			answer := helper.Ask(reader, "Конфіг уже існує. Перезаписати? (y/N)", "N")
			if !strings.EqualFold(answer, "y") {
				fmt.Println("Скасовано.")
				return nil
			}
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("не вдалося перевірити конфіг: %w", err)
		}
		cfg.Host = helper.Ask(reader, "Host", "127.0.0.1")
		for {
			s := helper.Ask(reader, "Port", "3306")

			_, err := strconv.Atoi(s)
			if err != nil {
				fmt.Println("Порт має бути числом, спробуй ще.")
				continue
			}
			cfg.Port = s
			break
		}
		cfg.UserName = helper.Ask(reader, "User", "root")
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}

		fmt.Print("Password: ")
		bytePwd, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			return err
		}
		fmt.Println()
		password := string(bytePwd)
		cfg.Password = password
		if password == "" {
			cfg.Password = "root"
		}
		cfg.BackupDir = helper.Ask(reader, "Backup dir", filepath.Join(home, "db-backups"))

		if err := os.MkdirAll(configDir, 0700); err != nil {
			return fmt.Errorf("не вдалося створити директорію конфігу: %w", err)
		}

		data, err := yaml.Marshal(cfg)
		if err != nil {
			return fmt.Errorf("не вдалося серіалізувати конфіг: %w", err)
		}
		if err := os.WriteFile(configPath, data, 0600); err != nil {
			return fmt.Errorf("не вдалося записати конфіг: %w", err)
		}

		fmt.Println("Конфіг збережено:", configPath)

		return nil

	},
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// initCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// initCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
