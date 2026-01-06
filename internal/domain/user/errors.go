package user

import "errors"

var(
	ErrEmailInvalid       = 	errors.New("email inválido")
	ErrEmailAlreadyExists = 	errors.New("email já está em uso")
	ErrPasswordTooShort   = 	errors.New("senha deve ter no mínimo 6 caracteres")
	ErrNameTooShort       = 	errors.New("nome deve ter no mínimo 4 caracteres")
	ErrDatabase           = 	errors.New("erro interno no banco de dados")
	ErrUserNotFound       = 	errors.New("usuário não encontrado")
	ErrHashPassword       = 	errors.New("falha ao criptografar senha")
	ErrInvalidCredentials = 	errors.New("email ou senha incorretos")
)