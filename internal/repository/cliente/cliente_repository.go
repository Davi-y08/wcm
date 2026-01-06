package cliente_repository

import (
	"context"
	"errors"
	"fmt"
	"gerenciamento/internal/domain/cliente"

	"gorm.io/gorm"
)

type ClienteRepository struct {
	db *gorm.DB
}

func NewClienteRepository(db *gorm.DB) *ClienteRepository{
	return &ClienteRepository{db: db}
}

func paginateAux(db *gorm.DB, page, pageSize int) *gorm.DB {
	return db.
		Limit(pageSize).
		Offset((page - 1) * pageSize)
}

//aa

func (r *ClienteRepository) RegisterClienteNormal(ctx context.Context, c *cliente.Cliente) error{
	return r.db.WithContext(ctx).Create(c).Error
}	

func (r *ClienteRepository) GetClienteById(ctx context.Context, id uint) (*cliente.Cliente, error){
	var client cliente.Cliente	

	result := r.db.WithContext(ctx).First(&client, id)
	
	if result.Error != nil{
		if errors.Is(result.Error, gorm.ErrRecordNotFound){
			return nil, gorm.ErrRecordNotFound
		}

		return nil, fmt.Errorf("get cliente by id: %w", result.Error)
	}

	return &client, nil
}

func (r *ClienteRepository) GetClientesByEmailOrNameOrTelefone(
	ctx context.Context,
	query string,
	page, pageSize int,
) ([]cliente.Cliente, error) {

	var clientes []cliente.Cliente

	db := r.db.WithContext(ctx).
		Model(&cliente.Cliente{}).
		Where(
			"similarity(nome, ?) > 0.3 OR similarity(email, ?) > 0.3 OR similarity(telefone, ?) > 0.3",
			query, query, query,
		).
		Order(
			gorm.Expr(
				"GREATEST(similarity(nome, ?), similarity(email, ?), similarity(telefone, ?)) DESC",
				query, query, query,
			),
		)

	err := paginateAux(db, page, pageSize).
		Find(&clientes).Error

	if err != nil {
		return nil, err
	}

	return clientes, nil
}

func (r *ClienteRepository) GetAllClientes(ctx context.Context, page, pageSize int) ([]cliente.Cliente, int, error){
	var clientes []cliente.Cliente
	var total int64

	db := r.db.WithContext(ctx).
	Model(&cliente.Cliente{}).
	Order(
		"id DESC",
	)

	err := paginateAux(db, page, pageSize).Find(&clientes).Error

	if err != nil{
		return nil, 0, err
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	return clientes, int(total), nil
}

func (r *ClienteFixoRepository) UpdateCliente(ctx context.Context, id uint, updates map[string]interface{}) error{
	result := r.db.WithContext(ctx).Model(&cliente.Cliente{}).
	Where("ID = ?", id).
	Updates(
		updates,
	)

	if result.Error != nil{
		return result.Error
	}

	if result.RowsAffected == 0{
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *ClienteRepository) GetClienteByTelefone(ctx context.Context, telefone string) (*cliente.Cliente, error){
	var client cliente.Cliente

	result := r.db.WithContext(ctx).Where("telefone = ?", telefone).First(&client)

	if result.Error != nil{
		if errors.Is(result.Error, gorm.ErrRecordNotFound){
			return nil, gorm.ErrRecordNotFound
		}

		return nil, result.Error
	}

	return &client, nil
}

func (r *ClienteRepository) HardDeleteCliente(ctx context.Context, id uint) error {
	result := r.db.
		WithContext(ctx).
		Unscoped().
		Delete(&cliente.Cliente{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *ClienteRepository) HardDeleteListClientes(
	ctx context.Context,
	ids []uint,
) error {

	if len(ids) == 0 {
		return nil
	}

	tx := r.db.WithContext(ctx).Begin()

	result := tx.
		Unscoped().
		Where("ID IN ?", ids).
		Delete(&cliente.Cliente{})

	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}

	if result.RowsAffected == 0 {
		tx.Rollback()
		return gorm.ErrRecordNotFound
	}

	return tx.Commit().Error
}


func (r *ClienteRepository) GetTotalClientes(ctx context.Context) (int, error){
	var total int64

	if err := r.db.Model(&cliente.Cliente{}).Count(&total).Error; err != nil{
		return 0, err
	}

	return int(total), nil
}
