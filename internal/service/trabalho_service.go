package service

import (
	"context"
	"errors"
	"fmt"
	"gerenciamento/internal/domain/cliente"
	"gerenciamento/internal/domain/trabalho"
	clienteRepo "gerenciamento/internal/repository/cliente"
	repo "gerenciamento/internal/repository/trabalho"
	"gorm.io/gorm"
)

type TrabalhoService struct{
	repo *repo.TrabalhoRepository
	clienteRepo *clienteRepo.ClienteRepository
	clienteFixoRepo *clienteRepo.ClienteFixoRepository
}

func NewTrabalhoService(repository *repo.TrabalhoRepository, cRepo *clienteRepo.ClienteRepository, cFixoRepo *clienteRepo.ClienteFixoRepository) (*TrabalhoService){
	return &TrabalhoService{repository, cRepo, cFixoRepo}
}

func (s *TrabalhoService) determinarStatusPagamento(valorTotal, valorPago float64) string {
    if valorPago == 0 {
        return trabalho.StatusPagamentoPendente
    }
    if valorTotal == valorPago {
        return trabalho.StatusPagamentoPago
    }
    return trabalho.StatusPagamentoParcial
}

func (s *TrabalhoService) VerificarAssociacaoDeCliente(ctx context.Context, dto trabalho.CreateTrabalhoDto, new_trabalho *trabalho.Trabalho) (*trabalho.Trabalho, error){
	var clienteFixo 	*cliente.ClienteFixo
	var clienteNormal 	*cliente.Cliente

	if dto.ClienteFixoID == nil && dto.ClienteID == nil{
		return nil, trabalho.ErrNilCliente
	}

	if dto.ClienteFixoID != nil && dto.ClienteID != nil{
		return nil, trabalho.ErrClienteDuplicado
	}

	if dto.ClienteFixoID != nil{
		getClienteFixo, err := s.clienteFixoRepo.GetClienteFixoById(ctx, *dto.ClienteFixoID)

		if err != nil{
			if errors.Is(err, gorm.ErrRecordNotFound){
				return nil, trabalho.ErrNilCliente
			}

			return nil, err
		}


		clienteFixo = getClienteFixo
	}

	if dto.ClienteID != nil{
		getCliente, err := s.clienteRepo.GetClienteById(ctx, *dto.ClienteID)

		if err != nil{
			if errors.Is(err, gorm.ErrRecordNotFound){
				return nil, trabalho.ErrNilCliente
			}

			return nil, err
		}


		clienteNormal = getCliente
	}

	if clienteFixo != nil{
		new_trabalho.ClienteFixoID = dto.ClienteFixoID
	}

	if clienteNormal != nil{
		new_trabalho.ClienteID = dto.ClienteID
	}

	return new_trabalho, nil
}

func (s *TrabalhoService) RegisterTrabalho(ctx context.Context, dto trabalho.CreateTrabalhoDto) (*trabalho.Trabalho, error){
	new_trabalho, err := trabalho.ValidateDto(dto)

	if err != nil{
		return nil, err
	}

	new_trabalho.StatusPagamento = s.determinarStatusPagamento(dto.ValorTotal, dto.ValorPago)
	s.VerificarAssociacaoDeCliente(ctx, dto, new_trabalho)
	
	if err := s.repo.RegisterTrabalho(ctx, new_trabalho); err != nil{
		return nil, ErrInDataBase
	}

	return new_trabalho, nil
}

func (s *TrabalhoService) GetTrabalhoPagamentoNaoConcluido(ctx context.Context, page, pageSize int) ([]trabalho.Trabalho, int, error){
	works, total, err := s.repo.GetTrabalhoPagamentoNaoConcluido(ctx, page, pageSize)

	if err != nil{
		return nil, 0, fmt.Errorf("list trabalhos pagamento nao concluido: %w", err)
	}

	return works, total, nil
}

func (s *TrabalhoService) GetTrabalhoByStatus(ctx context.Context, status string, page, pageSize int) ([]trabalho.Trabalho, int, error){
	works, total, err := s.repo.GetTrabalhoByStatus(ctx, status, page, pageSize)

	if err != nil{
		return nil, 0, fmt.Errorf("list trabalhos status: %w", err)
	}

	return works, total, nil
}

func (s *TrabalhoService) GetTrabalhoByStatusPagamento(ctx context.Context, status string, page, pageSize int) ([]trabalho.Trabalho, int, error){
	works, total, err := s.repo.GetTrabalhoByStatuPagamento(ctx, status, page, pageSize)

	if err != nil{
		return nil, 0, fmt.Errorf("list trabalhos status pagamento: %w", err)
	}

	return works, total, nil
}

func (s *TrabalhoService) HardDeleteTrabalho(ctx context.Context, id uint) (error){
	if id == 0{
		return ErrId
	}

	if err := s.repo.HardDeleteTrabalho(ctx, id); err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound){
			return trabalho.ErrTrabalhoNaoEncontrado
		}

		return ErrInDataBase
	}

	return nil
}

func (s *TrabalhoService) UpdateTrabalho(ctx context.Context, id uint, dto trabalho.UpdateTrabalhoDto) (error){
	if id == 0{
		return ErrId
	}

	updates, err := dto.ToUpdates()

	if err != nil{
		return err
	}

	if err := s.repo.UpdateTrabalho(ctx, id, updates); err != nil{
		fmt.Println("❌ Erro ao atualizar trabalho:", err)
		if errors.Is(err, gorm.ErrRecordNotFound){
			return trabalho.ErrTrabalhoNaoEncontrado
		}

		return ErrInDataBase
	}

	return nil
}

func (s *TrabalhoService) GetTrabalhosByPrioridade(ctx context.Context, prioridade string, page, pageSize int) ([]trabalho.Trabalho, int, error){
	works, total, err := s.repo.GetTrabalhosByPrioridade(ctx, prioridade, page, pageSize)

	if err != nil{
		return nil, 0, ErrInDataBase
	}

	return works, total, nil
}

func (s *TrabalhoService) GetTrabalhoById(ctx context.Context, id uint) (*trabalho.Trabalho, error){
	work, err := s.repo.GetTrabalhoById(ctx, id)

	if err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound){
			return nil, trabalho.ErrTrabalhoNaoEncontrado
		}

		return nil, ErrInDataBase
	}

	return work, nil
}

func (s *TrabalhoService) GetTotalTrabalhosProducao(ctx context.Context) (int, error){
	total, err := s.repo.GetTotalTrabalhosProducao(ctx)

	if err != nil{
		return 0, ErrInDataBase
	}

	return total, nil
}

func (s *TrabalhoService) GetTotalTrabalhosUrgentes(ctx context.Context) (int, error){
	total, err := s.repo.GetTotalTrabalhosUrgentes(ctx)

	if err != nil{
		return 0, ErrInDataBase
	}

	return total, nil
}

func (s *TrabalhoService) GetAReceber(ctx context.Context) (float64, error){
	aReceber, err := s.repo.GetAReceber(ctx)

	if err != nil{
		return 0, ErrInDataBase
	}

	return aReceber, nil
}