package trabalho

import (
	"time"

	"gerenciamento/internal/domain/cliente"
	"gorm.io/gorm"
)

type Trabalho struct {
	gorm.Model
	Titulo     			string 					`json:"titulo"`
	ClienteID 			*uint             		`json:"cliente_id"`
	Cliente   			*cliente.Cliente 		`gorm:"foreignKey:ClienteID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	ClienteFixoID 		*uint                  	`json:"cliente_fixo_id"`
	ClienteFixo   		*cliente.ClienteFixo   	`gorm:"foreignKey:ClienteFixoID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	DataTrabalho 		time.Time 				`json:"dt_trabalho"`
	Prazo      			int    					`json:"prazo"`
	Status     			string 					`json:"status"`
	Prioridade 			string 					`json:"prioridade"`
	ValorTotal 			float64 				`gorm:"type:decimal(10,2)"`
	ValorPago  			float64 				`gorm:"type:decimal(10,2)"`
	StatusPagamento 	string 					`json:"status_pagamento"`
	Cor             	string 					`json:"cor"`
}