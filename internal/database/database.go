package database

import (
	"database/sql"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"log"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./ecommerce.db")
	if err != nil {
		log.Fatal("Falha ao conectar ao banco de dados:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Banco de dados inacessível:", err)
	}

	createTables()
	fmt.Println("Banco de dados inicializado com sucesso!")
}

func createTables() {
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		role TEXT DEFAULT 'customer',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	productTable := `
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT,
		price REAL NOT NULL,
		stock INTEGER DEFAULT 0,
		category_id INTEGER,
		image_url TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	siteConfigTable := `
	CREATE TABLE IF NOT EXISTS site_configs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key TEXT UNIQUE NOT NULL,
		value TEXT,
		type TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	tables := []string{userTable, productTable, siteConfigTable}

	for _, table := range tables {
		_, err := DB.Exec(table)
		if err != nil {
			log.Fatalf("Erro ao criar tabela: %v", err)
		}
	}
}
