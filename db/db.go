package db

import (
	"fmt"
	"log"

	m "artery-backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() {
	dsn := "postgres://artery:micron8005@localhost:5433/artery_db?sslmode=disable"
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database", err)
	}
	fmt.Println("Connected to postgres")

	// Migration
	err = DB.AutoMigrate(&m.Board{}, &m.Card{})
	if err != nil {
		log.Fatalf("failed to migrate database %v", err)
	}
	fmt.Println("Database migrated")

}
