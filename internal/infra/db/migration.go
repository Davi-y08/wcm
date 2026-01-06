package db

import (
	"gerenciamento/internal/domain/cliente"
	"gerenciamento/internal/domain/pagamento"
	"gerenciamento/internal/domain/trabalho"
	"gerenciamento/internal/domain/user"

	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB){
	db.AutoMigrate(&user.User{})
	db.AutoMigrate(&cliente.Cliente{})
	db.AutoMigrate(&cliente.ClienteFixo{})
	db.AutoMigrate(&trabalho.Trabalho{})
	db.AutoMigrate(&pagamento.Pagamento{})
	db.AutoMigrate(&cliente.PagoEsseMesClienteFixo{})
}

