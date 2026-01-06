package handlers

import (
	"errors"
	"gerenciamento/internal/domain/cliente"
	mapErrors "gerenciamento/internal/http/http_errors"
	"gerenciamento/internal/httpx"
	"gerenciamento/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PagamentoClienteFixoHandler struct {
	pagamentoService *service.PagamentoClienteFixoService
}

func NewPagamentoClienteFixoHandler(
	ps *service.PagamentoClienteFixoService,
) *PagamentoClienteFixoHandler {
	return &PagamentoClienteFixoHandler{
		pagamentoService: ps,
	}
}

func (h *PagamentoClienteFixoHandler) TogglePagamento(c *gin.Context) {
	clienteFixoID, err := getIdFromQuery(c)

	if err != nil {
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	var dto cliente.UpdatePagamentoClienteFixoDto

	if err := c.ShouldBindJSON(&dto); err != nil {
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return
	}

	err = h.pagamentoService.TogglePagamento(
		c.Request.Context(),
		clienteFixoID,
		dto,
	)

	if err != nil {
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "pagamento atualizado com sucesso",
	})
}

func (h *PagamentoClienteFixoHandler) GetPagamentoByMesAno(c *gin.Context) {
	clienteFixoID, err := getIdFromQuery(c)

	if err != nil {
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	mes, err := strconv.Atoi(c.Query("mes"))
	if err != nil || mes < 1 || mes > 12 {
		c.Error(httpx.BadRequest(errors.New("mês inválido")))
		return
	}

	ano, err := strconv.Atoi(c.Query("ano"))
	if err != nil || ano < 2000 {
		c.Error(httpx.BadRequest(errors.New("ano inválido")))
		return
	}

	response, err := h.pagamentoService.FindByClienteMesAno(
		c.Request.Context(),
		clienteFixoID,
		mes,
		ano,
	)

	if err != nil {
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	c.JSON(http.StatusOK, response)
}


