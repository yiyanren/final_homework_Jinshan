package db

import (
	"logic-grpc-service/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init(dsn string) error {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	// Auto-migrate all models
	if err := db.AutoMigrate(
		&model.User{},
		&model.Job{},
		&model.CandidateProfile{},
		&model.Resume{},
		&model.Application{},
		&model.AIConversation{},
	); err != nil {
		return err
	}
	DB = db
	return nil
}
