package db

import (
	"fmt"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/nawafswe/restaurants-service/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() (*gorm.DB, error) {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	dbUser := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASS")
	enableLogger := os.Getenv("ENABLE_LOGGING")
	log.Printf("ParseBool ==> %v\n", enableLogger)
	var newLogger logger.Interface
	if v, _ := strconv.ParseBool(enableLogger); v {
		newLogger = logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
			logger.Config{
				SlowThreshold: time.Second, // Slow SQL threshold
				LogLevel:      logger.Info, // Log level
				Colorful:      true,        // Disable color
			},
		)
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=disable",
		host,
		port,
		dbUser,
		dbName,
		password,
	)
	DB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: newLogger})
	if err := DB.AutoMigrate(models.Restaurant{}, models.MenuItem{}, models.RestaurantOrders{}, models.OrderedItems{}); err != nil {
		log.Fatalf("failed to migrate db tables, err: %v", err)
	}
	if err != nil {
		return nil, err
	}
	fmt.Println("Database connection successful...")
	return DB, nil
}
