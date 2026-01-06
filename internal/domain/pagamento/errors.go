package pagamento

import "errors"

var (
	ErrValorInvalido = errors.New("valor inválido")
	ErrDataInvalida =  errors.New("data inválida")
	ErrMetodoInvalido =  errors.New("método inválido")
	ErrPagamentoNaoEncontrado = errors.New("pagamento não encontrado")
)