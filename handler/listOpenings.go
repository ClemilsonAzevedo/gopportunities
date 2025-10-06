package handler

import (
	"net/http"

	"github.com/clemilsonazevedo/gopportunities/schemas"
	"github.com/gin-gonic/gin"
)

func ListOpeningHandler(ctx *gin.Context) {
	openings := []schemas.Opening{}

	if err := db.Find(&openings).Error; err != nil {
		sendError(ctx, http.StatusInternalServerError, "error listining openings")
		return
	}

	sendSuccess(ctx, "list-openings", openings)
}
