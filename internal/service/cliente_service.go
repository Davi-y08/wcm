package service

import (
	"context"
	"errors"
	"gerenciamento/internal/domain/cliente"
	repo "gerenciamento/internal/repository/cliente"

	"gorm.io/gorm"
)

type ClienteService struct{
	repo *repo.ClienteRepository
}

func NewClienteService(repository *repo.ClienteRepository) *ClienteService{
	return &ClienteService{repository}
}

func (s *ClienteService) CreateClienteNormal(ctx context.Context, dto cliente.CreateDto) (*cliente.Cliente, error){

	existing, err := s.repo.GetClienteByTelefone(ctx, dto.Numero)

	if err != nil && !(errors.Is(err, gorm.ErrRecordNotFound)){
		return nil, ErrInDataBase
	}

	if existing != nil{
		return nil, cliente.ErrClienteExists
	}

	new_cliente := &cliente.Cliente{
		Nome: dto.Nome,
		Telefone: dto.Numero,
		Foto: dto.Foto,
		Observacao: dto.Observacao,
		Email: dto.Email,
	}

	if err := s.repo.RegisterClienteNormal(ctx, new_cliente); err != nil{
		return nil, ErrInDataBase
	}

	return new_cliente, nil
}

func (s *ClienteService) GetClienteById(ctx context.Context, id uint) (*cliente.Cliente, error){
	if id == 0{
		return nil, ErrId
	}

	existing, err := s.repo.GetClienteById(ctx, id)

	if err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, cliente.ErrClienteNotExisting	
		}

		return nil, ErrInDataBase
	}

	return existing, nil	
}

func (s *ClienteService) GetClientesByEmailOrNameOrTelefone(ctx context.Context, query string, page, pageSize int) ([]cliente.Cliente, error){
	clientes, err := s.repo.GetClientesByEmailOrNameOrTelefone(ctx, 
		query, 
		page, 
		pageSize,
	)

	if err != nil{
		return nil, ErrInDataBase
	}

	return clientes, nil
}

func (s *ClienteService) GetAllClientes(ctx context.Context, page, pageSize int) ([]cliente.Cliente, int, error){
	clientes, total, err := s.repo.GetAllClientes(ctx, page, pageSize)

	if err != nil{
		return nil, 0, ErrInDataBase
	}

	return clientes, total, nil
}

func (s *ClienteService) GetClienteByTelefone(ctx context.Context, telefone string) (*cliente.Cliente, error){
	if telefone == ""{
		return nil, cliente.ErrNotTelefone
	}

	existing, err := s.repo.GetClienteByTelefone(ctx, telefone)

	if err != nil{
		return nil, ErrInDataBase
	}

	if existing == nil{
		return nil, cliente.ErrClienteNotExisting
	}

	return existing, nil
}

func (s *ClienteService) GetTotalClientes(ctx context.Context) (int, error){
	total, err := s.repo.GetTotalClientes(ctx)

	if err != nil{
		return 0, ErrInDataBase
	}

	return total, nil
}

func (s *ClienteService) HardDeleteCliente(ctx context.Context, id uint) (error){
	err := s.repo.HardDeleteCliente(ctx, id)

	if err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound){
			return cliente.ErrClienteNotExisting
		}

		return ErrInDataBase
	}

	return nil
}

func (s *ClienteService) HardDeleteListClientes(ctx context.Context, ids []uint) error{
	err := s.repo.HardDeleteListClientes(ctx, ids)

	if err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound){
			return cliente.ErrClienteNotExisting
		}

		return ErrInDataBase
	}

	return nil
}