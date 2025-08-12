package controllers

import (
	"auth-example-api/internal/auth"
	"auth-example-api/internal/repository"
	"auth-example-api/model"
	"auth-example-api/model/dto"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Controller struct {
	repo *repository.Repo
	auth *auth.Auth
}

func New(repo *repository.Repo, au *auth.Auth) *Controller {
	return &Controller{repo: repo, auth: au}
}

func (c *Controller) RegisterRoutes(router *gin.Engine) {
	apiGroup := router.Group("/api")
	{
		authGroup := apiGroup.Group("/auth")
		{
			authGroup.POST("/login", c.login)
			authGroup.POST("/validate", c.validate)
		}
	}
}

func (c *Controller) login(ctx *gin.Context) {

	u := new(model.User)
	err := ctx.ShouldBindJSON(u)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !c.repo.CheckCredential(u) {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "wrong username or password"})
		return
	}

	token, err := c.auth.Token(u.Name)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

func (c *Controller) validate(ctx *gin.Context) {

	var t dto.Token

	err := ctx.ShouldBindJSON(&t)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := c.auth.ValidateToken(t.Token)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, user)
}
