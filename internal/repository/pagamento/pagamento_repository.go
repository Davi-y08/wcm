package pagamento_repository

import (
	"context"
	"gerenciamento/internal/domain/cliente"
	"gerenciamento/internal/domain/pagamento"
	"gerenciamento/internal/domain/trabalho"

	"gorm.io/gorm"
)

type PagamentoRepository struct {
	db *gorm.DB
}

func NewPagamentoRepository(db *gorm.DB) (*PagamentoRepository){
	return &PagamentoRepository{db: db}
}

func (r *PagamentoRepository) RegisterPagamento(ctx context.Context, p *pagamento.Pagamento) (error){
	return r.db.WithContext(ctx).Model(&pagamento.Pagamento{}).Create(p).Error
}

func (r *PagamentoRepository) GetById(ctx context.Context, id uint) (*pagamento.Pagamento, error){
	var pag pagamento.Pagamento

	if err := r.db.WithContext(ctx).Model(&pagamento.Pagamento{}).First(&pag, id).Error; err != nil{
		if err == gorm.ErrRecordNotFound{
			return nil, gorm.ErrRecordNotFound
		}

		return nil, err
	}

	return &pag, nil
}

func (r *PagamentoRepository) GetByMounth(ctx context.Context, mounth int, page int, pageSize int) ([]pagamento.Pagamento, int, error){
	var pag []pagamento.Pagamento
	var total int64

	filter := r.db.WithContext(ctx).Model(&pagamento.Pagamento{}).Where("EXTRACT(MONTH FROM data) = ?", mounth)
	result := filter.Limit(pageSize).
	Offset((page - 1) * pageSize).
	Order("ID DESC").
	Find(&pag)

	if result.Error != nil{
		return nil, 0, result.Error
	}

	if err := filter.Count(&total).Error; err != nil{
		return nil, 0, result.Error
	}

	return pag, int(total), nil
}

// Adicione 'year' (ano) aos parâmetros
func (r *PagamentoRepository) GetFaturamentoMensal(ctx context.Context, month int, year int) (float64, error) {
    var faturamento float64
    var faturamentoClientesFixos float64

    // 1. Correção na query de Trabalhos: Filtrar também pelo ANO
    // Nota: A sintaxe do EXTRACT depende do banco (Postgres/MySQL suportam, SQLite usa strftime)
    err := r.db.WithContext(ctx).
        Model(&trabalho.Trabalho{}).
        Select("COALESCE(SUM(valor_pago), 0)").
        Where("status_pagamento IN ? AND EXTRACT(MONTH FROM data_trabalho) = ? AND EXTRACT(YEAR FROM data_trabalho) = ?", 
            []string{"parcial", "pago"}, month, year).
        Scan(&faturamento).Error

    if err != nil {
        return 0, err
    }

    // 2. Correção na query de ClienteFixo: Filtrar pelo ANO na tabela de pagamentos
    // Como sua struct PagoEsseMesClienteFixo tem o campo 'Ano', devemos usá-lo.
    err2 := r.db.WithContext(ctx).
        Model(&cliente.ClienteFixo{}).
        Select("COALESCE(SUM(cliente_fixos.valor_mensal), 0)"). // Boa prática: especificar a tabela da coluna
        Joins("INNER JOIN pago_esse_mes_cliente_fixos p ON p.cliente_fixo_id = cliente_fixos.id").
        Where("p.mes = ? AND p.ano = ? AND p.pago = ?", month, year, true). // Adicionado filtro de Ano e checagem se está pago
        Scan(&faturamentoClientesFixos).Error

    if err2 != nil {
        return 0, err2
    }

    return faturamento + faturamentoClientesFixos, nil
}