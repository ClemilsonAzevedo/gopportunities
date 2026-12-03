package handler

import (
	"fmt"
	"net/http"

	"github.com/clemilsonazevedo/gopportunities/schemas"
	"github.com/gin-gonic/gin"
)

// @Summary Consultar oportunidade
// @Description Retorna uma oportunidade pelo identificador.
// @Tags openings
// @Produce json
// @Param id query int true "Identificador da oportunidade"
// @Success 200 {object} SuccessOpeningResponse
// @Failure 400 {object} ErrorResponse "Identificador obrigatório"
// @Failure 404 {object} ErrorResponse "Oportunidade não encontrada"
// @Failure 500 {object} ErrorResponse "Erro ao consultar a oportunidade"
// @Router /opening [get]
func ShowOpeningHandler(ctx *gin.Context) {
	id := ctx.Query("id")

	if id == "" {
		sendError(ctx, http.StatusBadRequest, errParamIsRequired("id", "queryParameter").Error())
	}

	opening := schemas.Opening{}

	if err := db.First(&opening, id).Error; err != nil {
		sendError(ctx, http.StatusNotFound, fmt.Sprintf("Opening with id: %s not found", id))
		return
	}

	if err := db.Find(&opening).Error; err != nil {
		sendError(ctx, http.StatusInternalServerError, fmt.Sprintf("error finding opening with id: %s", id))
		return
	}

	sendSuccess(ctx, "show-opening", opening)
}
