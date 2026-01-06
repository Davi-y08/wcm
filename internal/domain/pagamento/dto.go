package pagamento

import (
	"gerenciamento/internal/domain/cliente"
	"time"
)

type CreatePagamentoDto struct {
	ClienteID  uint      `json:"clienteID" binding:"required"`
	Valor      float64   `json:"valor" binding:"required,gt=0"`
	Metodo     string    `json:"metodo" binding:"required"`
	Data       time.Time `json:"data" binding:"required"`
	Observacao string `json:"observacao"`
}

type PagamentoResponse struct {
	ID         uint      		  `json:"id"`
	Cliente    cliente.Cliente    `json:"cliente"`
	Valor      float64            `json:"valor"`
	Metodo     string             `json:"metodo"`
	Observacao string             `json:"observacao,omitempty"`
	Data       time.Time          `json:"data"`
}


func NewPagamentoResponse(p *Pagamento) PagamentoResponse {
	return PagamentoResponse{
		ID:         p.ID,
		Cliente:    p.Cliente,
		Valor:      p.Valor,
		Metodo:     p.Metodo,
		Observacao: p.Observacao,
		Data:		p.Data,
	}
}
