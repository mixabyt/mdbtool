package db

import (
	"database/sql"
	"fmt"
	"regexp"
)

// систмені схеми, які не показуємо користувачу
var systemSchemas = []any{"information_schema", "performance_schema", "mysql", "sys"}

// DatabaseExists повідомляє, чи існує база з таким іменем.
func DatabaseExists(db *sql.DB, name string) (bool, error) {
	const q = "SELECT 1 FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?"
	var one int
	err := db.QueryRow(q, name).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func TableExists(db *sql.DB, database, table string) (bool, error) {
	ok, err := DatabaseExists(db, database)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, fmt.Errorf("бази даних з іменем %s не існує", database)
	}

	const q = `SELECT EXISTS (
    SELECT 1 
    FROM INFORMATION_SCHEMA.TABLES 
    WHERE TABLE_SCHEMA = ? 
    AND TABLE_NAME = ?
) AS table_exists;`

	var exists bool
	err = db.QueryRow(q, database, table).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// ListDatabases повертає користувацькі бази (без системних), відсортовані за іменем.
func ListDatabases(db *sql.DB) ([]string, error) {
	const q = `SELECT SCHEMA_NAME FROM information_schema.SCHEMATA
		WHERE SCHEMA_NAME NOT IN (?, ?, ?, ?)
		ORDER BY SCHEMA_NAME`
	rows, err := db.Query(q, systemSchemas...)
	if err != nil {
		return nil, err
	}
	return scanNames(rows)
}

// ListTablesLike повертає таблиці схеми, що відповідають LIKE-патерну, відсортовані за іменем.
func ListTablesLike(db *sql.DB, schema, pattern string) ([]string, error) {
	const q = `SELECT TABLE_NAME FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME LIKE ?
		ORDER BY TABLE_NAME`
	rows, err := db.Query(q, schema, pattern)
	if err != nil {
		return nil, err
	}
	return scanNames(rows)
}

// ListBackups повертає бекапи таблиці table — лише таблиці у форматі
// table_РРРРММДД_ГГХВСС, відсортовані від найновішого до найстарішого.
func ListBackups(db *sql.DB, schema, table string) ([]string, error) {
	// ^table_<8 цифр>_<6 цифр>$ — щоб не зачепити звичайні таблиці типу table_order
	pattern := "^" + regexp.QuoteMeta(table) + "_[0-9]{8}_[0-9]{6}$"
	const q = `SELECT TABLE_NAME FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME REGEXP ?
		ORDER BY TABLE_NAME DESC`
	rows, err := db.Query(q, schema, pattern)
	if err != nil {
		return nil, err
	}
	return scanNames(rows)
}

// scanNames зчитує перший стовпець кожного рядка у зріз рядків.
func scanNames(rows *sql.Rows) ([]string, error) {
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
