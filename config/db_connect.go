package config

import (
	"go_gorm/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"log"
)

var DB *gorm.DB

func migrateDB(db *gorm.DB, isMigrate bool) error {
	if isMigrate {
		err := db.AutoMigrate(
			&model.User{},
			&model.Profile{},
		)
		if err != nil {
			log.Fatal("Failed to migrate tables: ", err)
			return err
		}
		log.Println("Migrated tables successfully")
	}
	return nil
}

func ConnectDatabase() {
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	log.Println("Connected to database")

	errMigrateDB := migrateDB(db, false)
	if errMigrateDB != nil {
		return
	}
	DB = db
}

func GetDB() *gorm.DB {
	return DB
}
