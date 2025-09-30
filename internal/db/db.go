package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

type DB struct {
	Conn *sql.DB
}

func NewDB(dbURL string) *DB {
	conn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	return &DB{Conn: conn}
}

func (db *DB) GetAllCustomers() ([]string, error) {
	rows, err := db.Conn.Query("SELECT phone FROM customers")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []string
	for rows.Next() {
		var phone string
		if err := rows.Scan(&phone); err != nil {
			continue
		}
		customers = append(customers, phone)
	}
	return customers, nil
}
