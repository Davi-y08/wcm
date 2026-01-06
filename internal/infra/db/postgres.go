package db

import (
	"log"
	"os"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func LoadDbConfigs() (string) {
	db_credentials := os.Getenv("DB_CREDENTIALS")

	if db_credentials == ""{
		panic("DB_CREDENTIALS não configurado")
	}

	return db_credentials
}

func EnsurePgTrgmExtension(db *gorm.DB) error {
    sql := "CREATE EXTENSION IF NOT EXISTS pg_trgm;"
    
    result := db.Exec(sql)
    
    if result.Error != nil {
        log.Fatalf("Falha ao habilitar a extensão pg_trgm: %v", result.Error)
        return result.Error
    }
    log.Println("Extensão pg_trgm verificada/habilitada com sucesso.")
    return nil
}

func Connect() *gorm.DB{
	dsn := LoadDbConfigs()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil{
		log.Fatalf("erro ao se conectar com o banco de dados")
	}

	return db
}