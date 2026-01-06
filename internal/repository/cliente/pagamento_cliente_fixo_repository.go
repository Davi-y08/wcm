package cliente_repository

import (
	"context"
	"errors"
	"gerenciamento/internal/domain/cliente"

	"gorm.io/gorm"
)

type PagamentoClienteFixoRepository struct {
	db *gorm.DB
}

func NewPagamentoClienteFixoRepository(db *gorm.DB) *PagamentoClienteFixoRepository {
	return &PagamentoClienteFixoRepository{db: db}
}

func (r *PagamentoClienteFixoRepository) FindByClienteMesAno(ctx context.Context, clienteFixoID uint, mes int, ano int) (*cliente.PagoEsseMesClienteFixo, error) {
	var pag cliente.PagoEsseMesClienteFixo

	err := r.db.WithContext(ctx).Where(
		"cliente_fixo_id = ? AND mes = ? AND ano = ?",
		clienteFixoID, mes, ano,
	).First(&pag).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}

	return &pag, nil
}

func (r *PagamentoClienteFixoRepository) Create(
	ctx context.Context,
	p *cliente.PagoEsseMesClienteFixo,
) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *PagamentoClienteFixoRepository) UpdatePago(
	ctx context.Context,
	id uint,
	pago bool,
) error {

	result := r.db.WithContext(ctx).
		Model(&cliente.PagoEsseMesClienteFixo{}).
		Where("ID = ?", id).
		Update("pago", pago)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}