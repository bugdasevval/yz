package db

import (
	"database/sql"
	"fmt"
	"gocode/config"
)

const dbPrefix = "Users_"

type (
	DB struct {
		db *sql.DB
	}
	UsersDB interface {
		Ping() error
	}
)

func NewDB(db *sql.DB) *DB {
	postgresSQLDB := DB{
		db: db,
	}
	return &postgresSQLDB
}

func CreateUsersDbConnection() (*sql.DB, error) {
	Global := config.SetConfig(dbPrefix)
	connString := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		Global.DBHost,
		Global.DBPort,
		Global.DBName,
		Global.DBUser,
		Global.DBPassword)

	db, err := sql.Open("postgres", connString)

	if err != nil {
		return nil, err
	}
	return db, nil
}
func (db *DB) Ping() error {
	return db.db.Ping()
}
