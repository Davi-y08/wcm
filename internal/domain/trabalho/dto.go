package trabalho

import (
	"gerenciamento/internal/domain/cliente"
	"reflect"
	"time"
)

const (
    StatusEmProducao = "em_producao"
    StatusPagamentoPago = "pago"
    StatusPagamentoPendente = "pendente"
    StatusPagamentoParcial = "parcial"
	StatusConcluido = "concluido"
)

type CreateTrabalhoDto struct {
	ClienteID     	*uint `json:"cliente_id"`
	ClienteFixoID 	*uint `json:"cliente_fixo_id"`

	Titulo          string    `json:"titulo"`
	DataTrabalho    time.Time `json:"dt_trabalho"`
	Prazo           int       `json:"prazo"`
	//Status          string    `json:"status"`
	Prioridade      string    `json:"prioridade"`
	ValorTotal      float64   `json:"valor_total"`
	ValorPago       float64   `json:"valor_pago"`
	//StatusPagamento string    `json:"status_pagamento"`
	Cor             string    `json:"cor"`
}

type UpdateTrabalhoDto struct {
	Titulo          *string    `json:"titulo"`
	Descricao       *string    `json:"descricao"`
	DataTrabalho    *time.Time `json:"dt_trabalho"`
	Horario         *string    `json:"horario"`
	Prazo           *int       `json:"prazo"`
	Status          *string    `json:"status"`
	Prioridade      *string    `json:"prioridade"`
	ValorTotal      *float64   `json:"valor_total"`
	ValorPago       *float64   `json:"valor_pago"`
	StatusPagamento *string    `json:"status_pagamento"`
	Observacao      *string    `json:"observacao"`
	Cor             *string    `json:"cor"`
}

type TrabalhoResponse struct {
	ID              uint                  `json:"id"`
	Titulo          string                `json:"titulo"`
	Descricao       string                `json:"descricao"`
	DataTrabalho    time.Time             `json:"dt_trabalho"`
	Horario         string                `json:"horario"`
	Prazo           int                   `json:"prazo"`
	Status          string                `json:"status"`
	Prioridade      string                `json:"prioridade"`
	ValorTotal      float64               `json:"valor_total"`
	ValorPago       float64               `json:"valor_pago"`
	StatusPagamento string                `json:"status_pagamento"`
	Observacao      string                `json:"observacao"`
	Cor             string                `json:"cor"`

	Cliente     *cliente.Cliente     `json:"cliente,omitempty"`
	ClienteFixo *cliente.ClienteFixo `json:"cliente_fixo,omitempty"`

	Progresso     int       `json:"progresso"`
	DataFinal     time.Time `json:"data_final"`
	EntregaHoje   bool      `json:"entrega_hoje"`
	Atrasado      bool      `json:"atrasado"`
	DiasAtrasados int       `json:"dias_atrasados"`
	DiasRestantes int       `json:"dias_restantes"`
}

func NewTrabalhoResponse(t *Trabalho) TrabalhoResponse {
	agora := time.Now()

	dataFinal := CalcularDataFinal(t.DataTrabalho, t.Prazo)

	diasUteisPassados := ContarDiasUteis(t.DataTrabalho, agora)

	diasRestantes := t.Prazo - diasUteisPassados
	if diasRestantes < 0 {
		diasRestantes = 0
	}

	diasAtrasados := 0
	atrasado := false

	if agora.After(dataFinal) {
		atrasado = true
		diasAtrasados = ContarDiasUteis(
			dataFinal.AddDate(0, 0, 1),
			agora,
		)
	}

	return TrabalhoResponse{
		ID:               t.ID,
		Titulo:           t.Titulo,
		DataTrabalho:     t.DataTrabalho,
		Prazo:            t.Prazo,
		Status:           t.Status,
		Prioridade:       t.Prioridade,
		ValorTotal:       t.ValorTotal,
		ValorPago:        t.ValorPago,
		StatusPagamento:  t.StatusPagamento,
		Cor:              t.Cor,

		Cliente:     t.Cliente,
		ClienteFixo: t.ClienteFixo,

		Progresso:     Progresso(t.DataTrabalho, t.Prazo, agora),
		DiasRestantes: diasRestantes,
		DiasAtrasados: diasAtrasados,
		Atrasado:      atrasado,
		EntregaHoje:   sameDay(dataFinal, agora),
		DataFinal:     dataFinal,
	}
}

type updateRule struct {
	column   string
	value    any
	validate func(any) error
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func deref(v any) any {
	if v == nil {
		return nil
	}

	val := reflect.ValueOf(v)

	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return nil
		}
		return val.Elem().Interface()
	}

	return v
}

func (dto UpdateTrabalhoDto) updateRules() []updateRule {
	return []updateRule{
		{
			column: "titulo",
			value:  dto.Titulo,
			validate: func(v any) error {
				s, ok := v.(*string)
				if !ok || s == nil {
					return nil
				}
				if *s == "" {
					return ErrTituloFormat
				}
				return nil
			},
		},
		{
			column: "status",
			value:  dto.Status,
			validate: func(v any) error {
				s, ok := v.(*string)
				if !ok || s == nil {
					return nil
				}
				if *s == "" {
					return ErrStatusFormat
				}
				return nil
			},
		},
		{
			column: "prioridade",
			value:  dto.Prioridade,
			validate: func(v any) error {
				s, ok := v.(*string)
				if !ok || s == nil {
					return nil
				}
				if *s == "" {
					return ErrPrioridadeFormat
				}
				return nil
			},
		},
		{
			column: "status_pagamento",
			value:  dto.StatusPagamento,
			validate: func(v any) error {
				s, ok := v.(*string)
				if !ok || s == nil {
					return nil
				}
				if *s == "" {
					return ErrStatusPagamentoFormat
				}
				return nil
			},
		},
		{column: "descricao", value: dto.Descricao},
		{column: "data_trabalho", value: dto.DataTrabalho},
		{column: "horario", value: dto.Horario},
		{column: "prazo", value: dto.Prazo},
		{column: "valor_total", value: dto.ValorTotal},
		{column: "valor_pago", value: dto.ValorPago},
		{column: "observacao", value: dto.Observacao},
		{column: "cor", value: dto.Cor},
	}
}

func (dto UpdateTrabalhoDto) ToUpdates() (map[string]interface{}, error) {
	updates := make(map[string]interface{})

	for _, rule := range dto.updateRules() {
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

func ValidateDto(dto CreateTrabalhoDto) (*Trabalho ,error){
	new_trabalho := &Trabalho{
		Titulo: dto.Titulo,
		ValorTotal: dto.ValorTotal,
		ValorPago: dto.ValorPago,
		DataTrabalho: dto.DataTrabalho,
		Prioridade: dto.Prioridade,
		Status: StatusEmProducao,
		Cor: dto.Cor,
		Prazo: dto.Prazo,
	}

	
	
	if dto.Titulo == ""{
		return nil, ErrTituloFormat
	}

	if dto.Prioridade == ""{
		return nil, ErrPrioridadeFormat
	}

	if dto.Cor == ""{
		new_trabalho.Cor = ""
	}

	if dto.Prazo == 0{
		new_trabalho.Prazo = 4
	}

	return new_trabalho, nil
}