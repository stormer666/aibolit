package repository

import (
	"database/sql"
	"os"
)

func Migrate(db *sql.DB, path string) error {
	file, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	_, err = db.Exec(string(file))
	if err != nil {
		return err
	}

	return nil
}
