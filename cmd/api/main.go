package main

import (
	httpServer "gerenciamento/internal/http"
	"gerenciamento/internal/http/middlewares"
	db "gerenciamento/internal/infra/db"
	"gerenciamento/internal/service"
	"log"
	"os"
)

func main() {
    
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080" 
    }

    service.LoadJwtConfig()
    middlewares.LoadJwtConfig()
    database := db.Connect()

	if err := db.EnsurePgTrgmExtension(database); err != nil {
        log.Fatalf("a")
    }

    db.RunMigrations(database)

    router := httpServer.SetupRouter(database)

    addr := ":" + port 

    log.Println("API rodando em http://localhost:", port)

    router.Run(addr) 
}
