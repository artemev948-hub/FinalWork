package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `
CREATE TABLE scheduler (
id INTEGER PRIMARY KEY AUTOINCREMENT,
date CHAR(8) NOT NULL DEFAULT '',
title VARCHAR(255) NOT NULL DEFAULT '',
comment TEXT NOT NULL DEFAULT '',
repeat VARCHAR(128) NOT NULL DEFAULT '' CHECK (length(repeat) <= 128)
);
CREATE INDEX id_datesh ON scheduler (date);`

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)
	if err != nil && !install {
		return err
	}
	database, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	if install {
		_, err := database.Exec(schema)
		if err != nil {
			database.Close()
			return err
		}
	}
	db = database
	return nil
}

func Close() error {
	return db.Close()
}
