package handler

import (
	"fmt"
	"net/http"

	"github.com/clemilsonazevedo/gopportunities/schemas"
	"github.com/gin-gonic/gin"
)

// @Summary Excluir oportunidade
// @Description Exclui logicamente uma oportunidade pelo identificador.
// @Tags openings
// @Produce json
// @Param id query int true "Identificador da oportunidade"
// @Success 200 {object} SuccessOpeningResponse
// @Failure 400 {object} ErrorResponse "Identificador obrigatório"
// @Failure 404 {object} ErrorResponse "Oportunidade não encontrada"
// @Failure 500 {object} ErrorResponse "Erro ao excluir a oportunidade"
// @Router /opening [delete]
func DeleteOpeningHandler(ctx *gin.Context) {
	id := ctx.Query("id")

	if id == "" {
		sendError(ctx, http.StatusBadRequest, errParamIsRequired("id", "queryParameter").Error())
	}

	opening := schemas.Opening{}

	if err := db.First(&opening, id).Error; err != nil {
		sendError(ctx, http.StatusNotFound, fmt.Sprintf("Opening with id: %s not found", id))
		return
	}

	if err := db.Delete(&opening).Error; err != nil {
		sendError(ctx, http.StatusInternalServerError, fmt.Sprintf("erroe deleting opening with id: %s", id))
		return
	}

	sendSuccess(ctx, "delete-opening", opening)
}
