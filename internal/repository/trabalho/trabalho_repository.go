package trabalho_repository

import (
	"context"
	"gerenciamento/internal/domain/trabalho"
	"gorm.io/gorm"
)

type TrabalhoRepository struct {
	db *gorm.DB
}

func NewTrabalhoRepository(db *gorm.DB) (*TrabalhoRepository){
	return &TrabalhoRepository{db: db}
}

func paginateAux(db *gorm.DB, page, pageSize int) *gorm.DB {
	return db.
		Limit(pageSize).
		Offset((page - 1) * pageSize)
}

func (r *TrabalhoRepository) RegisterTrabalho(ctx context.Context, t *trabalho.Trabalho) (error) {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *TrabalhoRepository) GetTrabalhoById(ctx context.Context, id uint) (*trabalho.Trabalho, error){
	var work trabalho.Trabalho

	result := r.db.WithContext(ctx).First(&work, id)

	if result.Error != nil{
		if result.Error == gorm.ErrRecordNotFound{
			return nil, gorm.ErrRecordNotFound
		}

		return nil, result.Error
	}

	return &work, nil
}

func (r *TrabalhoRepository) GetTrabalhosByPrioridade(ctx context.Context, prioridade string, page, pageSize int) ([]trabalho.Trabalho, int, error){
	var works []trabalho.Trabalho
	var total int64	

	db := r.db.WithContext(ctx).Model(&trabalho.Trabalho{}).
	Where(
		"prioridade = ? AND status != ?", 
		prioridade, "concluido",
	)

	if err := db.Count(&total).Error; err != nil{
		return nil, 0, err
	}

	err := paginateAux(db, page, pageSize).Preload("Cliente").Preload("ClienteFixo").Find(&works).Error

	if err != nil{
		return nil, 0, err
	}

	return works, int(total), nil
}

func (r *TrabalhoRepository) GetTrabalhoPagamentoNaoConcluido(
	ctx context.Context, page, pageSize int,
) ([]trabalho.Trabalho, int, error) {

	var works []trabalho.Trabalho
	var total int64

	base := r.db.WithContext(ctx).
		Where("status_pagamento IN ?", []string{"parcial", "pendente"})

	if err := base.Model(&trabalho.Trabalho{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := paginateAux(base, page, pageSize).
		Preload("Cliente").
		Preload("ClienteFixo").
		Find(&works).Error

	if err != nil {
		return nil, 0, err
	}

	return works, int(total), nil
}


func (r *TrabalhoRepository) GetTrabalhoByStatus(ctx context.Context, status string, page, pageSize int) ([]trabalho.Trabalho, int, error){
	var works []trabalho.Trabalho
	var total int64

	db := r.db.WithContext(ctx).Model(&trabalho.Trabalho{}).
	Where(
		"status = ?", 
		status,
	)

	if err := db.Count(&total).Error; err != nil{
		return nil, 0, err
	}

	err := paginateAux(db, page, pageSize).Preload("Cliente").Preload("ClienteFixo").Find(&works).Error

	if err != nil{
		return nil, 0, err
	}

	return works, int(total), nil
}

func (r *TrabalhoRepository) GetTrabalhoByStatuPagamento(ctx context.Context, status string, page, pageSize int) ([]trabalho.Trabalho, int, error){
	var works []trabalho.Trabalho
	var total int64

	db := r.db.WithContext(ctx).Model(&trabalho.Trabalho{}).
	Where(
		"status_pagamento = ?", 
		status,
	)

	if err := db.Count(&total).Error; err != nil{
		return nil, 0, err
	}

	err := paginateAux(db, page, pageSize).Preload("Cliente").Preload("ClienteFixo").Find(&works).Error

	if err != nil{
		return nil, 0, err
	}

	return works, int(total), nil
}

func (r *TrabalhoRepository) GetTotalTrabalhosProducao(ctx context.Context) (int, error){
	var total int64	

	if err := r.db.WithContext(ctx).
	Model(&trabalho.Trabalho{}).
	Where("status = ?", "em_producao").
	Count(&total).Error; err != nil{
		return 0, err
	}

	return int(total), nil
}

func (r *TrabalhoRepository) HardDeleteTrabalho(ctx context.Context, id uint) error{
	result := r.db.WithContext(ctx).Unscoped().Delete(&trabalho.Trabalho{}, id)

	if result.Error != nil{
		return result.Error
	}

	if result.RowsAffected == 0{
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *TrabalhoRepository) UpdateTrabalho(ctx context.Context, id uint, updates map[string]interface{}) (error){
	result := r.db.WithContext(ctx).Model(&trabalho.Trabalho{}).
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

func (r *TrabalhoRepository) GetTotalTrabalhosUrgentes(ctx context.Context) (int, error){
	var total int64
	const PrioridadeUrgente = "urgente"

	if err := r.db.WithContext(ctx).Model(&trabalho.Trabalho{}).
	Where(
		"prioridade = ? AND status != ?", 
		PrioridadeUrgente, trabalho.StatusConcluido,
	).
	Count(&total).Error; err != nil{
		return 0, err
	}

	return int(total), nil
}

func (r *TrabalhoRepository) GetAReceber(ctx context.Context) (float64, error) {
	type result struct {
		TotalPendente float64
		TotalParcial  float64
		TotalPago     float64
	}

	var res result

	err := r.db.WithContext(ctx).
		Model(&trabalho.Trabalho{}).
		Select(`
			COALESCE(SUM(CASE WHEN status_pagamento = 'pendente' THEN valor_total ELSE 0 END), 0) AS total_pendente,
			COALESCE(SUM(CASE WHEN status_pagamento = 'parcial' THEN valor_total ELSE 0 END), 0) AS total_parcial,
			COALESCE(SUM(CASE WHEN status_pagamento = 'parcial' THEN valor_pago  ELSE 0 END), 0) AS total_pago
		`).
		Scan(&res).Error

	if err != nil {
		return 0, err
	}

	aReceber := (res.TotalParcial - res.TotalPago) + res.TotalPendente
	return aReceber, nil
}