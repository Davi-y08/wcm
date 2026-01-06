package handlers

import (
	"errors"
	"fmt"
	"gerenciamento/internal/domain/cliente"
	mapErrors "gerenciamento/internal/http/http_errors"
	"gerenciamento/internal/httpx"
	"gerenciamento/internal/service"
	"net/http"
	"github.com/gin-gonic/gin"
)

type ClienteFixoHandler struct {
	clienteFixoService *service.ClienteFixoService
}

func NewClienteFixoHandler(cs *service.ClienteFixoService) (*ClienteFixoHandler){
	return &ClienteFixoHandler{clienteFixoService: cs}
}

func NewClientesFixosResponseList(clientes []cliente.ClienteFixo) ([]cliente.ClienteFixoResponse){
	res := make([]cliente.ClienteFixoResponse, 0, len(clientes))
	
	for _, i := range clientes{
		res = append(res, cliente.NewClienteFixoResponse(&i))
	}

	return res
}

func (h *ClienteFixoHandler) UpdateClienteFixo(c *gin.Context){
	var dto cliente.UpdateClienteFixoDto

	if err := c.ShouldBindJSON(&dto); err != nil {
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return
	}

	id, err := getIdFromQuery(c)

	if err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	if err := h.clienteFixoService.UpdateClienteFixo(c.Request.Context(), id, dto); err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "cliente fixo atualizado com sucesso",
	})
}

func (h *ClienteFixoHandler) RegisterClienteFixo(c *gin.Context){
	var dto cliente.CreateClienteFixoDto

	if err := c.ShouldBindJSON(&dto); err != nil {
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return
	}

	new_cliente, err := h.clienteFixoService.CreateClienteFixo(c.Request.Context(), dto)

	if err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	c.Header("Location", fmt.Sprintf("/clientes-fixos/%d", new_cliente.ID))
	c.JSON(http.StatusCreated, cliente.NewClienteFixoResponse(new_cliente))
}

func (h *ClienteFixoHandler) GetTotalClientesFixosPagamentoPendente(c *gin.Context){
	total, err := h.clienteFixoService.GetTotalClientesFixosPagamentoPendente(c.Request.Context())

	if err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
	})
}

func (h *ClienteFixoHandler) GetReceitaMensal(c *gin.Context){
	receita, err := h.clienteFixoService.GetReceitaMensal(c.Request.Context())

	if err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"receita": receita,
	})
}

func (h *ClienteFixoHandler) GetTotalClientesFixosAtivos(c *gin.Context){
	total, err := h.clienteFixoService.GetTotalClientesFixosAtivos(c.Request.Context())

	if err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
	})
}

func (h *ClienteFixoHandler) GetClienteFixoById(c *gin.Context){
	id, err := getIdFromQuery(c)

	if err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	response, err := h.clienteFixoService.GetClienteFixoById(c.Request.Context(), id)

	if err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	c.JSON(http.StatusOK, cliente.NewClienteFixoResponse(response))
}

func (h *ClienteFixoHandler) GetClientesFixos(c *gin.Context){	
    page, pageSize := paginationQuery(c)

	clientes, total, err := h.clienteFixoService.GetClientesFixos(c.Request.Context(), page, pageSize)

	if err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
        "clientes": NewClientesFixosResponseList(clientes),
		"total": total,
		"page": page,
		"pageSize": pageSize,
    })
}

func (h *ClienteFixoHandler) GetClientesFixosByNameTelefone(c *gin.Context){
	query := c.Query("query")

	page, pageSize := paginationQuery(c)

	clientes, err := h.clienteFixoService.GetClientesFixosByTelefoneOrName(c.Request.Context(), query, page, pageSize)

	if err != nil{
		c.Error(mapErrors.MapErrorsClienteFixo(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"clientes": NewClientesFixosResponseList(clientes),
	})
}

func (h *ClienteFixoHandler) HardDeleteListClientes(c *gin.Context){
	var req cliente.DeleteIdsList

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return
	}

	err := h.clienteFixoService.HardDeleteListClientes(c.Request.Context(), req.IDs)

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		//c.JSON(http.StatusInternalServerError, gin.H{
			///"error": err.Error(),
		//})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "clientes deletados com sucesso",
	})
}