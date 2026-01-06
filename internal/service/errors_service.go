package service

import "errors"

var(
	ErrInvalidNumberPhone = errors.New("número de telefone inválido")
	ErrInDataBase = errors.New("ocorreu um erro com o banco de dados")
	ErrId = errors.New("id inválida")
	ErrNotQuery = errors.New("query vazia")
	ErrClienteNaoEncontrado =  errors.New("cliete não encontrado")	
)