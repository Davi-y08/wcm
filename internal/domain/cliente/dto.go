package cliente

import "reflect"

type CreateDto struct {
	Nome       string `json:"nome"`
	Numero     string `json:"numero" gorm:"size:13"`
	Foto       string `json:"foto"`
	Observacao string `json:"observacao"`
	Email      string `json:"email"`
}

type CreateClienteFixoDto struct {
	Nome             string  `json:"nome"`
	Telefone         string  `json:"telefone"`
	ValorMensal      float64 `json:"valor_mensal"`
	DiaVencimento    int     `json:"dia_vencimento"`
	DescricaoServico string  `json:"descricao_servico"`
	Status           string  `json:"status"`
	Foto             string  `json:"foto"`
}

type UpdateClienteFixoDto struct {
	Nome             *string  `json:"nome"`
	Telefone         *string  `json:"telefone"`
	ValorMensal      *float64 `json:"valor_mensal"`
	DiaVencimento    *int     `json:"dia_vencimento"`
	DescricaoServico *string  `json:"descricao_servico"`
	Status           *string  `json:"status"`
	Foto             *string  `json:"foto"`
}

type DeleteIdsList struct {
	IDs []uint `json:"ids" binding:"required,min=1"`
}

type updateRule struct {
	column   string
	value    any
	validate func(any) error
}

type ClienteResponse struct {
	ID         uint   	`json:"id"`
	Nome       string 	`json:"nome"`
	Telefone   string 	`json:"telefone" gorm:"size:13"`
	Foto       string 	`json:"foto"`
	Observacao string 	`json:"observacao"`
	Email      string 	`json:"email"`
}

type ClienteFixoResponse struct {
	ID               uint    					`json:"id"`
	Nome             string  					`json:"nome"`
	Telefone         string  					`json:"telefone"`
	ValorMensal      float64 					`json:"valor_mensal"`
	DiaVencimento    int     					`json:"dia_vencimento"`
	DescricaoServico string 					`json:"descricao_servico"`
	Status           string  					`json:"status"`
	Foto             string  					`json:"foto"`
	Pagamentos 		[]PagoEsseMesClienteFixo 	`gorm:"foreignKey:ClienteFixoID"`
}

type UpdatePagamentoClienteFixoDto struct {
	Mes  int  `json:"mes" binding:"required,min=1,max=12"`
	Ano  int  `json:"ano" binding:"required,min=2000"`
}

func NewClienteFixoResponse(p *ClienteFixo) ClienteFixoResponse {
	return ClienteFixoResponse{
		ID:               p.ID,
		Telefone:         p.Telefone,
		Foto:             p.Foto,
		Pagamentos: 	  p.Pagamentos,
		Status:           p.Status,
		DescricaoServico: p.DescricaoServico,
		ValorMensal:      p.ValorMensal,
		Nome:             p.Nome,
		DiaVencimento:    p.DiaVencimento,
	}
}

func NewClienteResponse(p *Cliente) ClienteResponse {
	return ClienteResponse{
		ID:         p.ID,
		Nome:       p.Nome,
		Telefone:   p.Telefone,
		Foto:       p.Foto,
		Email:      p.Email,
		Observacao: p.Observacao,
	}
}

func deref(v any) any {
	if v == nil {
		return nil
	}

	// Usa reflect para descobrir o que tem dentro da interface
	val := reflect.ValueOf(v)

	// Se for um ponteiro (ex: *string, *time.Time, *int)
	if val.Kind() == reflect.Ptr {
		// Se o ponteiro for nulo, retorna nil
		if val.IsNil() {
			return nil
		}
		// Retorna o valor real apontado (ex: string, time.Time, int)
		return val.Elem().Interface()
	}

	// Se não for ponteiro, retorna o valor original
	return v
}

func (dto UpdateClienteFixoDto) updateRulesClienteFixo() []updateRule {
	return []updateRule{
		{
			column: "nome",
			value:  dto.Nome,
			validate: func(v any) error {
				n, ok := v.(*string)
				if !ok || n == nil { return nil } 
				if len(*n) < 3 {
					return ErrNomeCliente
				}
				return nil
			},
		},
		{
			column: "telefone",
			value:  dto.Telefone,
			validate: func(v any) error {
				t, ok := v.(*string)
				if !ok || t == nil { return nil } 
				if len(*t) < 11 {
					return ErrTelefoneInvalido
				}
				return nil
			},
		},
		{
			column: "dia_vencimento",
			value:  dto.DiaVencimento,
			validate: func(v any) error {
				d, ok := v.(*int)
				if !ok || d == nil { return nil } 
				if *d < 1 || *d > 31 {
					return ErrDiaVencimentoInvalido
				}
				return nil
			},
		},
		{
			column: "valor_mensal",
			value:  dto.ValorMensal,
			validate: func(v any) error {
				d, ok := v.(*float64)
				if !ok || d == nil { return nil } 
				if *d < 0 {
					return ErrValorInvalido
				}
				return nil
			},
		},
		{
			column: "status",
			value:  dto.Status,
			validate: func(v any) error {
				d, ok := v.(*string)
				if !ok || d == nil { return nil } 
				if len(*d) == 0 {
					return ErrStatusInválido
				}
				return nil
			},
		},
		{
			column: "descricao_servico",
			value: dto.DescricaoServico,
		},
	}
}

func (dto UpdateClienteFixoDto) ToUpdates() (map[string]interface{}, error) {
    updates := make(map[string]interface{})

    for _, rule := range dto.updateRulesClienteFixo() {
        if rule.validate != nil {
            if err := rule.validate(rule.value); err != nil {
                return nil, err
            }
        }

        if rule.value != nil {
            val := deref(rule.value)
            if val != nil { 
                updates[rule.column] = val
            }
        }
    }

    if len(updates) == 0 {
        return nil, ErrNothingUpdate
    }

    return updates, nil
}