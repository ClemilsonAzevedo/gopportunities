package handler

import (
	"fmt"
	"net/http"

	"github.com/clemilsonazevedo/gopportunities/schemas"
	"github.com/gin-gonic/gin"
)

// @Summary Atualizar oportunidade
// @Description Atualiza os campos informados de uma oportunidade existente.
// @Tags openings
// @Accept json
// @Produce json
// @Param id query int true "Identificador da oportunidade"
// @Param request body UpdateOpeningRequest true "Campos a atualizar"
// @Success 200 {object} SuccessOpeningResponse
// @Failure 400 {object} ErrorResponse "Requisição inválida ou identificador ausente"
// @Failure 404 {object} ErrorResponse "Oportunidade não encontrada"
// @Failure 500 {object} ErrorResponse "Erro ao atualizar a oportunidade"
// @Router /opening [put]
func UpdateOpeningHandler(ctx *gin.Context) {
	request := UpdateOpeningRequest{}

	ctx.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errorf("Validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	id := ctx.Query("id")
	if id == "" {
		sendError(ctx, http.StatusBadRequest, errParamIsRequired("id", "queryParameter").Error())
		return
	}

	opening := schemas.Opening{}

	if err := db.First(&opening, id).Error; err != nil {
		sendError(ctx, http.StatusNotFound, fmt.Sprintf("Opening with id: %s not found", id))
		return
	}

	//Update opening
	if request.Role != "" {
		opening.Role = request.Role
	}

	if request.Company > "" {
		opening.Company = request.Company
	}

	if request.Location != "" {
		opening.Location = request.Location
	}

	if request.Remote != nil {
		opening.Remote = *request.Remote
	}

	if request.Link != "" {
		opening.Link = request.Link
	}

	if request.Salary > 0 {
		opening.Salary = request.Salary
	}

	//Save opening
	if err := db.Save(&opening).Error; err != nil {
		logger.Errorf("error updating opening: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	sendSuccess(ctx, "update-opening", &opening)
}
