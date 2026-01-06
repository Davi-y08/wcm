package handlers

import (
	"errors"
	"fmt"
	"gerenciamento/internal/domain/pagamento"
	mapErrors "gerenciamento/internal/http/http_errors"
	"gerenciamento/internal/httpx"
	"gerenciamento/internal/service"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type PagamentoHandler struct {
	service *service.PagamentoService
}

func NewPagamentoHandler(s *service.PagamentoService) *PagamentoHandler {
	return &PagamentoHandler{service: s}
}

func NewPagamentoResponseList(pagamentos []pagamento.Pagamento) []pagamento.PagamentoResponse {
	res := make([]pagamento.PagamentoResponse, 0, len(pagamentos))

	for _, p := range pagamentos {
		res = append(res, pagamento.NewPagamentoResponse(&p))
	}

	return res
}

func (h *PagamentoHandler) HandleCreatePagamento(c *gin.Context) {
	var dto pagamento.CreatePagamentoDto

	if err := c.ShouldBindJSON(&dto); err != nil {
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return
	}

	pag, err := h.service.RegisterPagamento(c.Request.Context(), dto)
	if err != nil {
		c.Error(mapErrors.MapErrorsPagamento(err))
		return
	}

	c.Header("Location", fmt.Sprintf("/pagamentos/%d", pag.ID))
	c.JSON(http.StatusCreated, pagamento.NewPagamentoResponse(pag))
}

func (h *PagamentoHandler) GetPagamentosByMounth(c *gin.Context){
	mounth := c.Query("mounth")
	mounth_int, err := strconv.Atoi(mounth)

	if mounth == "" || err != nil{
		c.Error(httpx.BadRequest(errors.New("query inválida")))
		return
	}

	page, pageSize := paginationQuery(c)

	pagamentos, total, err := h.service.GetPagamentosByMounth(c.Request.Context(), mounth_int, page, pageSize)

	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pagamentos": NewPagamentoResponseList(pagamentos),
		"total": total,
	})
}

func (h *PagamentoHandler) HandleGetPagamentoById(c *gin.Context){
	id, err := getIdFromQuery(c)

	if err != nil{
		c.Error(mapErrors.MapErrorsPagamento(err))
		return
	}

	pag, err := h.service.GetPagamentoById(c.Request.Context(), uint(id))

	if err != nil{
		c.Error(mapErrors.MapErrorsPagamento(err))
		return
	}

	c.JSON(http.StatusOK, pagamento.NewPagamentoResponse(pag))
}

func (h *PagamentoHandler) GetFaturamento(c *gin.Context) {
	mounth_string := c.Query("mounth")

	if mounth_string == "" {
		c.Error(errors.New("query inválida"))
		return
	}

	mounth, err := strconv.Atoi(mounth_string)

	if err != nil{
		c.Error(errors.New("query inválida"))
	}

	anoAtual := time.Now().Year()

	faturamento, err := h.service.GetFaturamento(c.Request.Context(), mounth, anoAtual)

	if err != nil {
		c.Error(mapErrors.MapErrorsPagamento(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"faturamento": faturamento})
}