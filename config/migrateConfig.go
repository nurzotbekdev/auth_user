package config

import "auth_user/models"

func MigrateConfig() {
	DB.AutoMigrate(&models.User{})
}
