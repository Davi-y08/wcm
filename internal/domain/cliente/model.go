package cliente

import (
	"time"

	"gorm.io/gorm"
)

type Cliente struct {
	gorm.Model
	Nome       string 	`json:"nome"`
	Telefone   string 	`json:"telefone" gorm:"size:16"`
	Foto 	   string 	`json:"foto"`
	Observacao string 	`json:"observacao"`
	Email 	   string 	`json:"email"`	
}

type ClienteFixo struct{
	gorm.Model
	Nome 			 string 					`json:"nome"`
	Telefone 		 string 					`json:"telefone"`
	ValorMensal 	 float64 					`json:"valor_mensal"`
	DiaVencimento 	 int 						`json:"dia_vencimento"`
	DescricaoServico string 					`json:"descricao_servico"`
	Status 			 string 					`json:"status"`
	Foto 			 string 					`json:"foto"`
	Pagamentos		 []PagoEsseMesClienteFixo 	`gorm:"foreignKey:ClienteFixoId;constraint:OnDelete:CASCADE"`
}

type PagoEsseMesClienteFixo struct{
	gorm.Model
	ClienteFixoId 	uint
	Mes 			int
	Ano				int
	Pago  			bool
	DataPagamento	*time.Time
}