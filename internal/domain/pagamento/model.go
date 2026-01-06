package pagamento

import (
	"gerenciamento/internal/domain/cliente"
	"time"

	"gorm.io/gorm"
)

type Pagamento struct {
	gorm.Model
	ClienteID  uint 			`json:"clienteID"`
	Cliente    cliente.Cliente 	`json:"cliente"`
	Valor 	   float64 			`json:"float64"`
	Data  	   time.Time 		`json:"data"`
	Metodo     string 			`json:"metodo"`
	Observacao string 			`json:"observacao"`
}