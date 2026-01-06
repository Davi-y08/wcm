package handlers

import (
	"errors"
	"gerenciamento/internal/domain/trabalho"
	"gerenciamento/internal/httpx"
	"gerenciamento/internal/service"
	"net/http"
	mapErrors "gerenciamento/internal/http/http_errors"

	"github.com/gin-gonic/gin"
)

type TrabalhoHandler struct {
	trabalhoService *service.TrabalhoService
}

// Construtor profissional (H maiúsculo)
func NewTrabalhoHandler(ts *service.TrabalhoService) *TrabalhoHandler {
	return &TrabalhoHandler{trabalhoService: ts}
}

// Helper para converter lista de trabalhos para responses
func newTrabalhoResponseList(trabalhos []trabalho.Trabalho) []trabalho.TrabalhoResponse {
	res := make([]trabalho.TrabalhoResponse, 0, len(trabalhos))
	for _, t := range trabalhos {
		res = append(res, trabalho.NewTrabalhoResponse(&t))
	}
	return res
}

// Helper para respostas paginadas
func respondPaginated(c *gin.Context, trabalhos []trabalho.Trabalho, total int, page, pageSize int) {
	c.JSON(http.StatusOK, gin.H{
		"trabalhos": newTrabalhoResponseList(trabalhos),
		"page":      page,
		"pageSize":  pageSize,
		"total":     total,
	})
}

func (h *TrabalhoHandler) RegisterTrabalho(c *gin.Context) {
	var dto trabalho.CreateTrabalhoDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return
	}

	newTrabalho, err := h.trabalhoService.RegisterTrabalho(c.Request.Context(), dto)
	if err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"trabalho": trabalho.NewTrabalhoResponse(newTrabalho),
	})
}

func (h *TrabalhoHandler) GetTrabalhoPagamentoNaoConcluido(c *gin.Context) {
	page, pageSize := paginationQuery(c)

	works, total, err := h.trabalhoService.GetTrabalhoPagamentoNaoConcluido(c.Request.Context(), page, pageSize)
	if err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	respondPaginated(c, works, total, page, pageSize)
}

// Trabalhos por status
func (h *TrabalhoHandler) GetTrabalhosByStatus(c *gin.Context) {
	status := c.Query("status")
	if status == "" {
		c.Error(httpx.BadRequest(errors.New("status inválido")))
		return
	}

	page, pageSize := paginationQuery(c)
	works, total, err := h.trabalhoService.GetTrabalhoByStatus(c.Request.Context(), status, page, pageSize)
	if err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	respondPaginated(c, works, total, page, pageSize)
}

func (h *TrabalhoHandler) GetTrabalhosByStatusPagamento(c *gin.Context) {
	status := c.Query("status")
	if status == "" {
		c.Error(httpx.BadRequest(errors.New("status inválido")))
		return
	}

	page, pageSize := paginationQuery(c)
	works, total, err := h.trabalhoService.GetTrabalhoByStatusPagamento(c.Request.Context(), status, page, pageSize)
	if err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	respondPaginated(c, works, total, page, pageSize)
}

// Trabalhos por prioridade
func (h *TrabalhoHandler) GetTrabalhosByPrioridade(c *gin.Context) {
	prioridade := c.Query("prioridade")
	if prioridade == "" {
		c.Error(httpx.BadRequest(errors.New("prioridade inválida")))
		return
	}

	page, pageSize := paginationQuery(c)
	works, total, err := h.trabalhoService.GetTrabalhosByPrioridade(c.Request.Context(), prioridade, page, pageSize)
	if err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	respondPaginated(c, works, total, page, pageSize)
}

// Atualiza trabalho
func (h *TrabalhoHandler) UpdateTrabalho(c *gin.Context) {
	id, err := getIdFromQuery(c)
	if err != nil {
		c.Error(httpx.BadRequest(errors.New("id inválido")))
		return
	}

	var dto trabalho.UpdateTrabalhoDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return
	}

	if err := h.trabalhoService.UpdateTrabalho(c.Request.Context(), id, dto); err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "trabalho atualizado com sucesso"})
}

// Busca por ID
func (h *TrabalhoHandler) GetTrabalhoById(c *gin.Context) {
	id, err := getIdFromQuery(c)
	if err != nil {
		c.Error(httpx.BadRequest(errors.New("id inválido")))
		return
	}

	work, err := h.trabalhoService.GetTrabalhoById(c.Request.Context(), id)
	if err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	c.JSON(http.StatusOK, trabalho.NewTrabalhoResponse(work))
}

// Totais e métricas
func (h *TrabalhoHandler) GetTotalTrabalhosProducao(c *gin.Context) {
	total, err := h.trabalhoService.GetTotalTrabalhosProducao(c.Request.Context())
	if err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"total": total})
}

func (h *TrabalhoHandler) GetTotalTrabalhosUrgentes(c *gin.Context) {
	total, err := h.trabalhoService.GetTotalTrabalhosUrgentes(c.Request.Context())
	if err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"total": total})
}

func (h *TrabalhoHandler) GetAReceber(c *gin.Context) {
	aReceber, err := h.trabalhoService.GetAReceber(c.Request.Context())
	if err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"receber": aReceber})
}

// Deletar trabalho permanentemente
func (h *TrabalhoHandler) HardDeleteTrabalho(c *gin.Context) {
	id, err := getIdFromQuery(c)
	if err != nil {
		c.Error(httpx.BadRequest(errors.New("id inválido")))
		return
	}

	if err := h.trabalhoService.HardDeleteTrabalho(c.Request.Context(), uint(id)); err != nil {
		c.Error(mapErrors.MapErrorsTrabalho(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "trabalho deletado com sucesso"})
}
