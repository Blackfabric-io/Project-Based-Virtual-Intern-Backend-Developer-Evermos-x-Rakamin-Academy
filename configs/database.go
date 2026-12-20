package configs

import (
	"fmt"
	"log"
	"os"

	"evermos-project/internal/domain"

	"github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

// RequireEnv returns the value of an environment variable and stops the
// program when it is empty, so a missing secret never falls back to a default.
func RequireEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("environment variable %s is required", name)
	}
	return value
}

func dsn() string {
	config := mysql.NewConfig()
	config.User = RequireEnv("DB_USER")
	config.Passwd = RequireEnv("DB_PASSWORD")
	config.Net = "tcp"
	config.Addr = fmt.Sprintf("%s:%s", RequireEnv("DB_HOST"), RequireEnv("DB_PORT"))
	config.DBName = RequireEnv("DB_NAME")
	config.ParseTime = true
	config.Params = map[string]string{"charset": "utf8mb4"}
	return config.FormatDSN()
}

func InitDB() {
	db, err := gorm.Open(gormmysql.Open(dsn()), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}
	DB = db
	log.Println("database connected")
}

func Migrate() {
	if err := DB.AutoMigrate(&domain.User{}, &domain.Store{}, &domain.Product{}); err != nil {
		log.Fatal("failed to migrate database: ", err)
	}
}
