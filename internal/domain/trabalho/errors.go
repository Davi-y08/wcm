package trabalho

import "errors"

var(
	ErrTituloFormat 				= 	errors.New("o titulo não pode estar vazio")
	ErrStatusFormat 				= 	errors.New("o status não pode estar vazio")
	ErrStatusPagamentoFormat 		= 	errors.New("o status do pagamento não pode estar vazio")
	ErrPrioridadeFormat 			= 	errors.New("a prioridade não deve estar vazia")
	ErrNilCliente 					= 	errors.New("a cliente não deve estar vazio")
	ErrStatusInvalidOrNotRegister 	= 	errors.New("o status está inválido ou nenhum trabalho foi cadastrado")
	ErrPrioridade 					= 	errors.New("prioridade não existente ou nenhum trabalho cadastrado")
	ErrWorkNotExistis 				= 	errors.New("trabalho não existente")
	ErrTrabalhoNaoEncontrado 		= 	errors.New("trabalho não encontrado")
	ErrNothingUpdate				= 	errors.New("nada para atualizar")
	ErrClienteDuplicado 			=	errors.New("clientes duplicados")
)