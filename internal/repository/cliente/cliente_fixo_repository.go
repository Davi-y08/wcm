package cliente_repository

import (
	"context"
	"errors"
	"gerenciamento/internal/domain/cliente"
	"gorm.io/gorm"
)

type ClienteFixoRepository struct {
	db *gorm.DB
}

func NewClienteFixoRepository(db *gorm.DB) *ClienteFixoRepository{
	return &ClienteFixoRepository{db: db}
}

func (r *ClienteFixoRepository) RegisterClienteFixo(ctx context.Context, c *cliente.ClienteFixo) error{
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *ClienteFixoRepository) GetClienteFixoById(ctx context.Context, id uint) (*cliente.ClienteFixo, error){
	var client cliente.ClienteFixo

	result := r.db.WithContext(ctx).First(&client, id)
	
	if result.Error != nil{
		if errors.Is(result.Error, gorm.ErrRecordNotFound){
			return nil, gorm.ErrRecordNotFound
		}

		return nil, result.Error
	}

	return &client, nil
}

func (r *ClienteFixoRepository) GetClientesFixosByTelefoneOrName(
	ctx context.Context, 
	query string, 
	page, 
	pageSize int,
) ([]cliente.ClienteFixo, error) {

	var clientes []cliente.ClienteFixo

	db := r.db.WithContext(ctx).Model(&cliente.ClienteFixo{}).
	Where(
		"similarity(nome, ?) > 0.3 OR similarity(telefone, ?) > 0.3",
		query, query,
	).
	Order(
		gorm.Expr(
			"GREATEST(similarity(nome, ?), similarity(telefone, ?)) DESC",
			query, query,
		),
	)

	err := paginateAux(db, page, pageSize).
	Find(&clientes).Error

	if err != nil{
		return nil, err
	}

	return clientes, nil
}

func (r *ClienteFixoRepository) GetClientesFixos(ctx context.Context, ano, page, pageSize int) ([]cliente.ClienteFixo, int, error) {
	var clientes []cliente.ClienteFixo
	var total int64

	db := r.db.WithContext(ctx).
	Model(&cliente.ClienteFixo{}).
	Order(
		"ID DESC",
	)

	err := paginateAux(db, page, pageSize).Preload("Pagamentos", "ano = ?", ano).Find(&clientes).Error

	if err != nil{
		return nil, 0, err
	}

	if err := db.Count(&total).Error; err != nil{
		return nil, 0, err
	}

	return clientes, int(total), nil
}

func (r *ClienteFixoRepository) UpdateClienteFixo(ctx context.Context, id uint, updates map[string]interface{}) error{
	result := r.db.WithContext(ctx).Model(&cliente.ClienteFixo{}).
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

func (r *ClienteFixoRepository) DeleteClienteFixo(ctx context.Context, id uint) (error){
	result := r.db.WithContext(ctx).Delete(&cliente.ClienteFixo{}, id)

	if result.Error != nil{
		return result.Error
	}

	if result.RowsAffected == 0{
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *ClienteFixoRepository) GetTotalClientesFixosAtivos(ctx context.Context) (int, error){
	var total int64

	if err := r.db.WithContext(ctx).Model(&cliente.ClienteFixo{}).
	Where(
		"status = ?", "ativo",
	).Count(&total).Error; err != nil{
		return 0, err
	}

	return int(total), nil
}

func (r *ClienteFixoRepository) GetTotalClientesFixosPagamentoPendente(ctx context.Context) (int, error){
	var total int64

	if err := r.db.WithContext(ctx).Model(&cliente.ClienteFixo{}).
	Where(
		"pago_esse_mes = ?", false,
	).
	Count(&total).Error; err != nil{
		return 0, err
	}

	return int(total), nil
}

func (r *ClienteFixoRepository) GetReceitaMensal(ctx context.Context) (float64, error){
	var receita float64

	if err := r.db.WithContext(ctx).Model(cliente.ClienteFixo{}).
	Select(
		"COALESCE(SUM(valor_mensal), 0) AS receita",
	).
	Scan(&receita).Error; err != nil{
		return 0, err
	}

	return receita, nil
}

func (r *ClienteFixoRepository) GetClienteFixoByTelefone(ctx context.Context, telefone_query string) (*cliente.ClienteFixo, error){
	var client cliente.ClienteFixo

	result := r.db.WithContext(ctx).Where("telefone = ?", telefone_query).First(&client)

	if result.Error != nil{
		if errors.Is(result.Error, gorm.ErrRecordNotFound){
			return nil, gorm.ErrRecordNotFound
		}

		return nil, result.Error
	}

	return &client, nil
}

func (r *ClienteFixoRepository) HardDeleteListClientes(
	ctx context.Context,
	ids []uint,
) error {

	if len(ids) == 0 {
		return nil
	}

	tx := r.db.WithContext(ctx).Begin()

	// 1️⃣ Apaga pagamentos (filhos)
	if err := tx.
		Unscoped().
		Where("cliente_fixo_id IN ?", ids).
		Delete(&cliente.PagoEsseMesClienteFixo{}).Error; err != nil {

		tx.Rollback()
		return err
	}

	// 2️⃣ Apaga clientes fixos (pais)
	result := tx.
		Unscoped().
		Where("ID IN ?", ids).
		Delete(&cliente.ClienteFixo{})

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
