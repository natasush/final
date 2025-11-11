package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `CREATE TABLE scheduler (
"id" INTEGER PRIMARY KEY,
"date"  CHAR(8) NOT NULL DEFAULT '',
"title" VARCHAR(255),
"comment" TEXT,
"repeat" VARCHAR (128)
); 

CREATE INDEX index_date ON scheduler (date);`

func Init(dbFile string) error {
	// Проверяем существование файла базы данных
	_, err := os.Stat(dbFile)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("error checking database file: %v", err)
	}
	var install bool
	if err != nil {
		install = true
	}
	// если install равен true, после открытия БД требуется выполнить
	// sql-запрос с CREATE TABLE и CREATE INDEX
	// Открываем базу данных
	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("failed to open the database: %v", err)
	}

	if install {
		_, err := db.Exec(schema)
		if err != nil {
			return fmt.Errorf("error creating table: %v", err)
		}
	}
	return nil
}

// Exec выполняет запрос на запись в базе данных планировщика
func Exec(query string, args ...any) (sql.Result, error) {
	if db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}
	return db.Exec(query, args...)
}
