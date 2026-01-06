package http

import (
	"gerenciamento/internal/http/handlers"
	"gerenciamento/internal/http/middlewares"
	cliente_repository "gerenciamento/internal/repository/cliente"
	pagamento_repository "gerenciamento/internal/repository/pagamento"
	trabalho_repository "gerenciamento/internal/repository/trabalho"
	user_repository "gerenciamento/internal/repository/user"
	"gerenciamento/internal/service"
    "github.com/unrolled/secure"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
    r := gin.Default()

    r.Use(middlewares.SecurityHeaders())

    securityMiddleware := secure.New(secure.Options{
        FrameDeny: true, // implementar as outras opções de segurança....
    })
    
    secureFunc := func () gin.HandlerFunc {
        return func(c *gin.Context) {
            err := securityMiddleware.Process(c.Writer, c.Request)

            // If there was an error, do not continue.
            if err != nil {
                c.Abort()
                return
            }

            // Avoid header rewrite if response is a redirection.
            if status := c.Writer.Status(); status > 300 && status < 399 {
                c.Abort()
            }
        }
    }

    r.Use(secureFunc())
    r.Use(middlewares.ErrorHandler())
    r.Use(gin.Logger())

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "go",
		})
	})

	r.GET("/favicon.ico", func(c *gin.Context) {
    	c.Status(204) 
	})

    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:5173", "", ""}, 
        AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        AllowCredentials: true,
    }))

    userRepo := user_repository.NewUserRepository(db)
    userService := service.NewUserService(userRepo)
    userHandler := handlers.NewUserHandler(userService)

    clienteFixoRepo := cliente_repository.NewClienteFixoRepository(db)
    clienteFixoService := service.NewClienteFixoService(clienteFixoRepo)
    clienteFixoHandler := handlers.NewClienteFixoHandler(clienteFixoService)

    clienteRepo := cliente_repository.NewClienteRepository(db)
    clienteService := service.NewClienteService(clienteRepo)
    clienteHandler := handlers.NewClienteHandler(clienteService)

    trabalhoRepo := trabalho_repository.NewTrabalhoRepository(db)
    trabalhoService := service.NewTrabalhoService(trabalhoRepo, clienteRepo, clienteFixoRepo)
    trabalhoHandler := handlers.NewTrabalhoHandler(trabalhoService)

    pagamentoRepo := pagamento_repository.NewPagamentoRepository(db)
    pagamentoService := service.NewPagamentoService(pagamentoRepo, clienteRepo)
    pagamentoHandler := handlers.NewPagamentoHandler(pagamentoService)

    pagamentoClienteFixoRepo := cliente_repository.NewPagamentoClienteFixoRepository(db)
    pagamentoClienteFixoService := service.NewPagamentoClienteFixoService(pagamentoClienteFixoRepo)
    pagamentoClienteFixoHandler := handlers.NewPagamentoClienteFixoHandler(pagamentoClienteFixoService)


    public := r.Group("/public")
    {
        public.POST("/login", userHandler.Login)

        auth := public.Group("/auth")
        {
            auth.GET("/me", func(ctx *gin.Context) {
                userID, _ := ctx.Get("user_id")
    
                ctx.JSON(200, gin.H{
                    "user_id": userID,
                })
            })
        }

    }

    private := r.Group("/private")
    private.Use(middlewares.JWTAuthMiddleware())
    {

        clientes := private.Group("/clientes")
        {
            clientes.POST("/register", clienteHandler.RegisterCliente)
            
            clientes.GET("/total-clientes", clienteHandler.GetTotalClientes) 

            clientes.GET("/by-id", clienteHandler.GetClienteById)
            clientes.GET("/by-telefone", clienteHandler.GetClientesByTelefone)

            clientes.GET("/all", clienteHandler.GetAllClientesNormais)
            clientes.GET("/search", clienteHandler.GetClientesNormaisByNameEmailTelefone)

            clientes.DELETE("/delete-list", clienteHandler.HardDeleteListClientes)
        }

        clientesFixos := private.Group("/clientes-fixos")
        {
            clientesFixos.POST("/register", clienteFixoHandler.RegisterClienteFixo)
            clientesFixos.PUT("/update", clienteFixoHandler.UpdateClienteFixo)

            clientesFixos.GET("/by-id", clienteFixoHandler.GetClienteFixoById)
            clientesFixos.GET("/all", clienteFixoHandler.GetClientesFixos)
            clientesFixos.GET("/search", clienteFixoHandler.GetClientesFixosByNameTelefone)
            clientesFixos.GET("/total-ativos", clienteFixoHandler.GetTotalClientesFixosAtivos)
            clientesFixos.GET("/total-pendentes", clienteFixoHandler.GetTotalClientesFixosPagamentoPendente)
            clientesFixos.GET("/receita-mensal", clienteFixoHandler.GetReceitaMensal)

            clientesFixos.PUT("/pagamento/toggle", pagamentoClienteFixoHandler.TogglePagamento)
            clientesFixos.GET("/pagamento", pagamentoClienteFixoHandler.GetPagamentoByMesAno)

            clientesFixos.DELETE("delete-list", clienteFixoHandler.HardDeleteListClientes)
        }

        trabalhos := private.Group("/trabalhos")
        {
            trabalhos.POST("/register", trabalhoHandler.RegisterTrabalho)
            trabalhos.PUT("/update", trabalhoHandler.UpdateTrabalho)
            
            trabalhos.GET("/receber", trabalhoHandler.GetAReceber)
            trabalhos.GET("/total-trabalhos-urgentes", trabalhoHandler.GetTotalTrabalhosUrgentes)
            trabalhos.GET("/total-trabalhos-producao", trabalhoHandler.GetTotalTrabalhosProducao)
            trabalhos.GET("/pagamento-nao-concluido", trabalhoHandler.GetTrabalhoPagamentoNaoConcluido)
            trabalhos.GET("/by-status", trabalhoHandler.GetTrabalhosByStatus)
            trabalhos.GET("/by-status-pagamento", trabalhoHandler.GetTrabalhosByStatusPagamento)
            trabalhos.GET("/by-prioridade", trabalhoHandler.GetTrabalhosByPrioridade)
            trabalhos.GET("/by-id", trabalhoHandler.GetTrabalhoById)
            
            trabalhos.DELETE("delete", trabalhoHandler.HardDeleteTrabalho)
        }

        pagamentos := private.Group("/pagamentos")
        {
            pagamentos.POST("/register", pagamentoHandler.HandleCreatePagamento)
            pagamentos.GET("/by-id", pagamentoHandler.HandleGetPagamentoById)
            pagamentos.GET("/by-mounth", pagamentoHandler.GetPagamentosByMounth)
            pagamentos.GET("/faturamento", pagamentoHandler.GetFaturamento)
        }
    }

    return r
}
