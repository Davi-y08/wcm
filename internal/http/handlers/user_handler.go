package handlers

import (
	"errors"
	"gerenciamento/internal/domain/user"
	mapErrors "gerenciamento/internal/http/http_errors"
	"gerenciamento/internal/httpx"
	"gerenciamento/internal/service"
	"net/http"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}
////////////////////////////////////////////////////////////////////////////////
// Fazer a implementação de: paginations, auth, async
func NewUserHandler(us *service.UserService) *UserHandler{
	return &UserHandler{userService: us}
}

func (h *UserHandler) CreateUser(c *gin.Context){
	var dto user.CreateUserDto
	
	if err := c.ShouldBindJSON(&dto); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error: ": "corpo inválido",
		})
		return
	}
	
	new_user, err := h.userService.CreateUser(c.Request.Context(), dto.Email, dto.Name, dto.Password)

	if err != nil{
		c.Error(mapErrors.MapErrorsUser(err))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id": new_user.ID,
		"email": new_user.Email,
		"name": new_user.Name,
	})
}

func (h *UserHandler) GetUserByEmail(c *gin.Context){
	email_query := c.Query("email")

	if email_query == ""{
		c.Error(httpx.BadRequest(errors.New("query inválida")))
		return
	}

	user, err := h.userService.GetUserByEmail(c.Request.Context(), email_query)

	if err != nil{
		c.Error(mapErrors.MapErrorsUser(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"email": user.Email,
		"nome": user.Name,
		"id": user.ID,
	})
}

func (h *UserHandler) GetUserById(c *gin.Context){
	id, err := getIdFromQuery(c)

	if err != nil {
		c.Error(httpx.BadRequest(errors.New("id inválida")))
		return
	}

	user, err := h.userService.GetUserById(c.Request.Context(), id)

	if err != nil{
		c.Error(mapErrors.MapErrorsUser(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"email": user.Email,
		"nome": user.Name,
		"id": user.ID,
	})
}

func (h *UserHandler) Login(c *gin.Context) {
	var dto user.LoginDto

	if err := c.ShouldBindJSON(&dto); err != nil{
		c.Error(httpx.BadRequest(errors.New("corpo inválido")))
		return 
	}

	user, err := h.userService.Login(c.Request.Context(), dto.Email, dto.Password)

	if err != nil{
		c.Error(mapErrors.MapErrorsUser(err))
		return
	}

	token, err := service.GenerateTokenJwt(user.ID)

	if err != nil || token == ""{
		c.Error(httpx.Internal(errors.New("erro ao gerar token jwt")))
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "access_token",
		Value:    token,
		Path:     "/",
		MaxAge:   1800,
		Secure:   true,              
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode, 
	})

	c.JSON(http.StatusOK, gin.H{
    	"message": "login realizado com sucesso",
	})
}