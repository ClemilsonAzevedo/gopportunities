package handler

import (
	"net/http"

	"github.com/clemilsonazevedo/gopportunities/schemas"
	"github.com/gin-gonic/gin"
)

// @Summary Listar oportunidades
// @Description Retorna as oportunidades não excluídas logicamente.
// @Tags openings
// @Produce json
// @Success 200 {object} SuccessOpeningsResponse
// @Failure 500 {object} ErrorResponse "Erro ao consultar as oportunidades"
// @Router /openings [get]
func ListOpeningHandler(ctx *gin.Context) {
	openings := []schemas.Opening{}

	if err := db.Find(&openings).Error; err != nil {
		sendError(ctx, http.StatusInternalServerError, "error listining openings")
		return
	}

	sendSuccess(ctx, "list-openings", openings)
}
