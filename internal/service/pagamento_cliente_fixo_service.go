package service

import (
	"context"
	"errors"
	"gerenciamento/internal/domain/cliente"
	repo "gerenciamento/internal/repository/cliente"
	"gorm.io/gorm"
)

type PagamentoClienteFixoService struct {
	repo *repo.PagamentoClienteFixoRepository
}

func NewPagamentoClienteFixoService(
	repository *repo.PagamentoClienteFixoRepository,
) *PagamentoClienteFixoService {
	return &PagamentoClienteFixoService{
		repo: repository,
	}
}

func (s *PagamentoClienteFixoService) FindByClienteMesAno(ctx context.Context, clienteFixoID uint, mes, ano int) (*cliente.PagoEsseMesClienteFixo, error){
	if clienteFixoID == 0{
		return nil, ErrId
	}

	if mes == 0 || ano == 0{
		return nil, nil // provisório
	}
	
	response, err := s.repo.FindByClienteMesAno(ctx, clienteFixoID, mes, ano)
	
	if err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound){
			return nil, cliente.ErrClienteNotExisting
		}

		return nil, ErrInDataBase
	}

	return response, nil
}

func (s *PagamentoClienteFixoService) TogglePagamento(
    ctx context.Context,
    clienteFixoID uint,
    dto cliente.UpdatePagamentoClienteFixoDto,
) error {

    // Busca o pagamento
    pag, err := s.repo.FindByClienteMesAno(
        ctx,
        clienteFixoID,
        dto.Mes,
        dto.Ano,
    )

    // CORREÇÃO AQUI: Use !errors.Is() ao invés de !=
    if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
        // Sugestão: Logar o erro real aqui para debug: fmt.Println("Erro ao buscar:", err)
        return ErrInDataBase
    }

    // Se o registro não existe (err é RecordNotFound OU pag é nil), CRIA O PAGAMENTO
    if errors.Is(err, gorm.ErrRecordNotFound) || pag == nil {
        return s.repo.Create(ctx, &cliente.PagoEsseMesClienteFixo{
            ClienteFixoId: clienteFixoID,
            Mes:           dto.Mes,
            Ano:           dto.Ano,
            Pago:          true, // Ao criar pelo toggle, assume-se que está pagando
        })
    }

    // Se já existe, apenas inverte o status
    return s.repo.UpdatePago(ctx, pag.ID, !pag.Pago)
}


