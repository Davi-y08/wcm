package handlers

import (
	"errors"
	"fmt"
	"gerenciamento/internal/domain/cliente"
	"gerenciamento/internal/httpx"
	"gerenciamento/internal/service"
	"net/http"
	"strconv"
	mapErrors "gerenciamento/internal/http/http_errors"
	"github.com/gin-gonic/gin"
)

type ClienteHandler struct {
	clienteService *service.ClienteService
}

func NewClienteHandler(cs *service.ClienteService) (*ClienteHandler){
	return &ClienteHandler{clienteService: cs}
}

func paginationQuery(c *gin.Context) (int, int){
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	
    if err != nil || page < 1 {
        page = 1
    }

    pageSize, err := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
    if err != nil || pageSize < 1 {
        pageSize = 20
    }

	return page, pageSize
}

func getIdFromQuery(c *gin.Context) (uint, error){
	id_string := c.Query("id")

	if id_string == "" {
		return 0, service.ErrNotQuery
	}

	id, err := strconv.ParseUint(id_string, 10, 32)

	if err != nil{
		return 0, service.ErrId
	}

	return uint(id), nil
}

func NewClienteResponse(clientes []cliente.Cliente) ([]cliente.ClienteResponse){
	res := make([]cliente.ClienteResponse, 0, len(clientes))
	
	for _, i := range clientes{
		res = append(res, cliente.NewClienteResponse(&i))
	}

	return res
}

func (h *ClienteHandler) RegisterCliente(c *gin.Context){
	var dto cliente.CreateDto

	if err := c.ShouldBindJSON(&dto); err != nil {
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return
	}

	new_cliente, err := h.clienteService.CreateClienteNormal(c.Request.Context(), dto)

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	c.Header("Location", fmt.Sprintf("/clientes/%d", new_cliente.ID))
	c.JSON(http.StatusCreated, cliente.NewClienteResponse(new_cliente))
}

func (h *ClienteHandler) GetClienteById(c *gin.Context){
	id, err := getIdFromQuery(c)

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	response, err := h.clienteService.GetClienteById(c.Request.Context(), id)

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	c.JSON(http.StatusOK, cliente.NewClienteResponse(response))
}

func (h *ClienteHandler) GetTotalClientes(c *gin.Context){
	total, err := h.clienteService.GetTotalClientes(c.Request.Context())

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"total": total,
	})
}

func (h *ClienteHandler) GetClientesByTelefone(c *gin.Context){
	telefone := c.Query("telefone")
	
	if telefone == ""{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "telefone vazio",
		})
		return
	}

	response, err := h.clienteService.GetClienteByTelefone(c.Request.Context(), telefone)

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	c.JSON(http.StatusOK, cliente.NewClienteResponse(response))
}

func (h *ClienteHandler) GetAllClientesNormais(c *gin.Context){
    page, pageSize := paginationQuery(c)

	clientes, total, err := h.clienteService.GetAllClientes(c.Request.Context(), page, pageSize)

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"clientes": NewClienteResponse(clientes),
		"total": total,
	})
}

func (h *ClienteHandler) GetClientesNormaisByNameEmailTelefone(c *gin.Context){
	query := c.Query("query")

	page, pageSize := paginationQuery(c)

	clientes, err := h.clienteService.GetClientesByEmailOrNameOrTelefone(c.Request.Context(), query, page, pageSize)

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"clientes": NewClienteResponse(clientes),
	})
}

func (h *ClienteHandler) HardDeleteCliente(c *gin.Context){
	id, err := getIdFromQuery(c)

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	erro := h.clienteService.HardDeleteCliente(c.Request.Context(), id)

	if erro != nil{
		c.Error(mapErrors.MapErrorsClientes(erro))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "cliente deletado com sucesso",
	})
}

func (h *ClienteHandler) HardDeleteListClientes(c *gin.Context){
	var req cliente.DeleteIdsList

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return
	}

	err := h.clienteService.HardDeleteListClientes(c.Request.Context(), req.IDs)

	if err != nil{
		c.Error(mapErrors.MapErrorsClientes(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "clientes deletados com sucesso",
	})
}