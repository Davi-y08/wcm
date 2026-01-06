package service

import (
	"context"
	"errors"
	"gerenciamento/internal/domain/cliente"
	repo "gerenciamento/internal/repository/cliente"
	"time"

	"gorm.io/gorm"
)

type ClienteFixoService struct{
	repo *repo.ClienteFixoRepository
}

func NewClienteFixoService(repository *repo.ClienteFixoRepository) *ClienteFixoService{
	return &ClienteFixoService{repository}
}

func (s *ClienteFixoService) CreateClienteFixo(ctx context.Context, dto cliente.CreateClienteFixoDto) (*cliente.ClienteFixo, error){
	if len(dto.Telefone) < 11{
		return nil, ErrInvalidNumberPhone
	}

	existing, err := s.repo.GetClienteFixoByTelefone(ctx, dto.Telefone)

	if err != nil && !(errors.Is(err, gorm.ErrRecordNotFound)){
		return nil, ErrInDataBase
	}

	if existing != nil{
		return nil, cliente.ErrClienteExists
	}

	new_cliente := &cliente.ClienteFixo{
		Nome: dto.Nome,
		Telefone: dto.Telefone,
		Foto: dto.Foto,
		DescricaoServico: dto.DescricaoServico,
		Status: dto.Status,
		DiaVencimento: dto.DiaVencimento,
		ValorMensal: dto.ValorMensal,
	}

	if err := s.repo.RegisterClienteFixo(ctx, new_cliente); err != nil{
		return nil, ErrInDataBase
	}

	return new_cliente, nil
}

func (s *ClienteFixoService) GetClienteFixoById(ctx context.Context, id uint) (*cliente.ClienteFixo, error){
	if id == 0{
		return nil, ErrId
	}

	existing, err := s.repo.GetClienteFixoById(ctx, id)

	if err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, cliente.ErrClienteNotExisting
		}

		return nil, ErrInDataBase
	}

	return existing, nil	
}

func (s *ClienteFixoService) GetClientesFixosByTelefoneOrName(ctx context.Context, query string, page, pageSize int) ([]cliente.ClienteFixo, error){
	clientes, err := s.repo.GetClientesFixosByTelefoneOrName(ctx, query, page, pageSize)

	if err != nil{
		return nil, ErrInDataBase
	}

	return clientes, nil
}

func (s *ClienteFixoService) GetClientesFixos(ctx context.Context, page, pageSize int) ([]cliente.ClienteFixo, int, error){
	anoAtual := time.Now().Year()
	clientes, total, err := s.repo.GetClientesFixos(ctx, anoAtual, page, pageSize)
		
	if err != nil{
		return nil, 0, ErrInDataBase
	}

	return clientes, total, nil
}

func (s *ClienteFixoService) GetTotalClientesFixosPagamentoPendente(ctx context.Context) (int, error){
	total, err := s.repo.GetTotalClientesFixosPagamentoPendente(ctx)

	if err != nil{
		return 0, ErrInDataBase
	}

	return total, nil
}

func (s *ClienteFixoService) GetTotalClientesFixosAtivos(ctx context.Context) (int, error){
	total, err := s.repo.GetTotalClientesFixosAtivos(ctx)

	if err != nil{
		return 0, ErrInDataBase
	}

	return total, nil
}

func (s *ClienteFixoService) GetReceitaMensal(ctx context.Context) (float64, error){
	receita, err := s.repo.GetReceitaMensal(ctx)

	if err != nil{
		return 0, ErrInDataBase
	}

	return receita, nil
}

func (s *ClienteFixoService) UpdateClienteFixo(ctx context.Context, id uint, dto cliente.UpdateClienteFixoDto) (error){		
	if id == 0 {
		return ErrId
	}

	updates, err := dto.ToUpdates()

	if err != nil{
		return err
	}

	if err := s.repo.UpdateClienteFixo(ctx, id, updates); err != nil{
		if err == gorm.ErrRecordNotFound{
			return cliente.ErrClienteNotExisting
		}
		return ErrInDataBase
	}
		
	return nil
}

func (s *ClienteFixoService) HardDeleteListClientes(ctx context.Context, ids []uint) error{
	err := s.repo.HardDeleteListClientes(ctx, ids)

	if err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound){
			return cliente.ErrClienteNotExisting
		}

		return ErrInDataBase
	}

	return nil
}