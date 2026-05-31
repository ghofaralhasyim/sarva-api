package database

import (
	"log"
	"sarvaapi/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(cfg *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// if err := db.AutoMigrate(
	// 	&model.Admin{},
	// 	&model.Room{},
	// 	&model.ExtraOption{},
	// 	&model.Booking{},
	// 	&model.BookingExtra{},
	// 	&model.Payment{},
	// ); err != nil {
	// 	log.Fatal("Failed to migrate database:", err)
	// }

	log.Println("Database connected and migrated successfully")
	return db
}
