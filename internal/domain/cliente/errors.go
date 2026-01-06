package cliente

import "errors"

var (
	ErrClienteExists 			= 	errors.New("esse cliente já existe no banco de dados")
	ErrClienteNotExisting  		= 	errors.New("o cliente não existe")
	ErrNotTelefone 				= 	errors.New("telefone não pode estar vazio")
	ErrClientesNaoExiste  		= 	errors.New("nenhum cliente encontrado")
	ErrInvalidTipo 		  		= 	errors.New("tipo de cliente inválido")
	ErrUpdateCliente 			= 	errors.New("erro ao atualizar cliente")
	ErrNomeCliente				= 	errors.New("nome do cliente inválido")
	ErrIdClienteInvalida 		= 	errors.New("id do cliente inválida")
	ErrTelefoneInvalido     	= 	errors.New("número de telefone inválido")
	ErrDiaVencimentoInvalido	=	errors.New("dia de vencimento inválido")
	ErrValorInvalido			=	errors.New("valor mensal inválido")
	ErrStatusInválido			=	errors.New("status do cliente inválido")
	ErrNothingUpdate 			= 	errors.New("nada para atualizar")
)