package handler

import (
	"github.com/clemilsonazevedo/gopportunities/config"
	"github.com/clemilsonazevedo/gopportunities/schemas"
	"gorm.io/gorm"
)

var (
	logger *config.Logger
	db     *gorm.DB
)

func InitializeHandler() {
	logger = config.GetLogger()
	db = config.GetSqlite()
}

type ErrorResponse struct {
	Message   string `json:"message"`
	ErrorCode int    `json:"errorCode"`
}

type SuccessOpeningResponse struct {
	Message string          `json:"message"`
	Data    schemas.Opening `json:"data"`
}

type SuccessOpeningsResponse struct {
	Message string            `json:"message"`
	Data    []schemas.Opening `json:"data"`
}
