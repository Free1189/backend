package handler

import(
	"gorm.io/gorm"
	"github.com/Free1189/backend/config"
)

var (
	logger *config.Logger
	db *gorm.DB
)

func InitializeHandler() {
	logger = config.GetLogger("handler")
	db = config.GetPostgreSQL()
}

