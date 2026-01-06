package handlers

import (
	"errors"
	"gerenciamento/internal/domain/cliente"
	"gerenciamento/internal/domain/pagamento"
	"gerenciamento/internal/domain/trabalho"
	"gerenciamento/internal/domain/user"
	"gerenciamento/internal/httpx"
	"gerenciamento/internal/service"
)

func MapErrorsClientes(err error) *httpx.AppError {
	switch {
	case errors.Is(err, cliente.ErrClienteExists):
		return httpx.Conflict(err)

	case errors.Is(err, cliente.ErrTelefoneInvalido):
		return httpx.BadRequest(err)

	case errors.Is(err, cliente.ErrClienteNotExisting):
		return httpx.NotFound(err)

	case errors.Is(err, cliente.ErrClientesNaoExiste):
		return httpx.NotFound(err)

	case errors.Is(err, service.ErrInDataBase):
		return httpx.Internal(err)

	default:
		return httpx.Internal(err)
	}
}

func MapErrorsTrabalho(err error) *httpx.AppError {
	switch {
	case errors.Is(err, trabalho.ErrTituloFormat),
		errors.Is(err, trabalho.ErrStatusFormat),
		errors.Is(err, trabalho.ErrStatusPagamentoFormat),
		errors.Is(err, trabalho.ErrPrioridadeFormat),
		errors.Is(err, trabalho.ErrNilCliente),
		errors.Is(err, trabalho.ErrNothingUpdate):
		return httpx.BadRequest(err)

	case errors.Is(err, trabalho.ErrWorkNotExistis),
		errors.Is(err, trabalho.ErrTrabalhoNaoEncontrado):
		return httpx.NotFound(err)

	case errors.Is(err, trabalho.ErrStatusInvalidOrNotRegister),
		errors.Is(err, trabalho.ErrPrioridade):
		return httpx.Conflict(err)

	default:
		return httpx.Internal(err)
	}
}

func MapErrorsPagamento(err error) *httpx.AppError {
	switch {
	case errors.Is(err, pagamento.ErrValorInvalido),
		errors.Is(err, pagamento.ErrDataInvalida),
		errors.Is(err, pagamento.ErrMetodoInvalido):
		return httpx.BadRequest(err)

	case errors.Is(err, pagamento.ErrPagamentoNaoEncontrado):
		return httpx.NotFound(err)

	default:
		return httpx.Internal(err)
	}
}

func MapErrorsUser(err error) *httpx.AppError {
	switch {
	case errors.Is(err, user.ErrEmailInvalid),
		errors.Is(err, user.ErrPasswordTooShort),
		errors.Is(err, user.ErrNameTooShort):
		return httpx.BadRequest(err)

	case errors.Is(err, user.ErrEmailAlreadyExists):
		return httpx.Conflict(err)

	case errors.Is(err, user.ErrInvalidCredentials):
		return httpx.Unauthorized(err)

	case errors.Is(err, user.ErrUserNotFound):
		return httpx.NotFound(err)

	case errors.Is(err, user.ErrHashPassword):
		return httpx.Internal(err)

	default:
		return httpx.Internal(err)
	}
}

func MapErrorsClienteFixo(err error) *httpx.AppError {
	switch {
	case errors.Is(err, service.ErrInvalidNumberPhone),
		errors.Is(err, service.ErrNotQuery):
		return httpx.BadRequest(err)

	case errors.Is(err, cliente.ErrClienteExists):
		return httpx.Conflict(err)

	case errors.Is(err, cliente.ErrClienteNotExisting),
		errors.Is(err, cliente.ErrClientesNaoExiste):
		return httpx.NotFound(err)

	case errors.Is(err, service.ErrInDataBase):
		return httpx.Internal(err)

	default:
		return httpx.Internal(err)
	}
}
