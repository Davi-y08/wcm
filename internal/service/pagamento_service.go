package service

import (
	"context"
	"gerenciamento/internal/domain/cliente"
	"gerenciamento/internal/domain/pagamento"
	repoCliente "gerenciamento/internal/repository/cliente"
	repo "gerenciamento/internal/repository/pagamento"
	"gorm.io/gorm"
)

type PagamentoService struct{
	repo *repo.PagamentoRepository
	repoCliente *repoCliente.ClienteRepository
}

func NewPagamentoService(r *repo.PagamentoRepository, rCliente *repoCliente.ClienteRepository) *PagamentoService{
	return &PagamentoService{r, rCliente}
}

func (s *PagamentoService) RegisterPagamento(ctx context.Context, dto pagamento.CreatePagamentoDto) (*pagamento.Pagamento, error){
	if dto.ClienteID == 0{
		return nil, cliente.ErrIdClienteInvalida
	}

	if dto.Valor < 0{
		return nil, pagamento.ErrValorInvalido
	} //

	if dto.Data.IsZero(){
		return nil, pagamento.ErrDataInvalida
	}

	if !(dto.Metodo == "pix" || dto.Metodo == "dinheiro" || dto.Metodo == "transferencia"){
		return nil, pagamento.ErrMetodoInvalido
	}

	cliente, err := s.repoCliente.GetClienteById(ctx, dto.ClienteID)

	if err != nil{
		if err == gorm.ErrRecordNotFound{
			return nil, ErrClienteNaoEncontrado
		}

		return nil, ErrInDataBase
	}

	new_pagamento := &pagamento.Pagamento{
		ClienteID: dto.ClienteID,
		Cliente: *cliente,
		Metodo: dto.Metodo,
		Observacao: dto.Observacao,
		Valor: dto.Valor,
		Data: dto.Data,
	}
	

	if err := s.repo.RegisterPagamento(ctx, new_pagamento); err != nil{
		return nil, ErrInDataBase
	}

	return new_pagamento, nil
}

func (s *PagamentoService) GetPagamentoById(ctx context.Context, id uint) (*pagamento.Pagamento, error){
	if id == 0{
		return nil, ErrId
	}

	pag, err := s.repo.GetById(ctx, id)

	if err != nil{
		if err == gorm.ErrRecordNotFound{
			return nil, pagamento.ErrPagamentoNaoEncontrado
		}

		return nil, ErrInDataBase
	}

	return pag, nil
} 

func (s *PagamentoService) GetPagamentosByMounth(ctx context.Context, mounth int, page, pageSize int) ([]pagamento.Pagamento, int, error){
	pagamentos, total, err := s.repo.GetByMounth(ctx, mounth, page, pageSize)

	if err != nil{
		return nil, 0, ErrInDataBase
	}

	return pagamentos, total, nil
}

func (s *PagamentoService) GetFaturamento(ctx context.Context, mounth, year int) (float64, error){
	faturamento, err := s.repo.GetFaturamentoMensal(ctx, mounth, year)

	if err != nil{
		return 0, ErrInDataBase
	}

	return faturamento, nil
}