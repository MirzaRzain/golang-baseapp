package main

import (
	"database/sql"
	"golang-redis/internal/config"
	"golang-redis/internal/db"
	"log"
)

func main() {
	db := conProvider()

	// TEST KONEKSI
	if err := db.Ping(); err != nil {
		log.Fatalf("❌ Database TIDAK terhubung: %v", err)
	}

	log.Println("✅ Database berhasil terhubung")

	// jangan lupa close
	defer db.Close()
}

func conProvider() *sql.DB{
	var (
		cfg = config.NewConfig()
	)

	db, err := db.NewDatabase(cfg)
	if err != nil {
		log.Printf("ERROR setup database : %s", err.Error())
	}

	return db
}
