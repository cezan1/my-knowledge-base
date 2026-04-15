package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"knowledge-base/application/user"
)

type AuthController struct {
	registerUserUseCase *user.RegisterUserUseCase
	loginUserUseCase    *user.LoginUserUseCase
}

func NewAuthController(registerUserUseCase *user.RegisterUserUseCase, loginUserUseCase *user.LoginUserUseCase) *AuthController {
	return &AuthController{
		registerUserUseCase: registerUserUseCase,
		loginUserUseCase:    loginUserUseCase,
	}
}

func (c *AuthController) Register(ctx *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
		Name     string `json:"name" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.registerUserUseCase.Execute(user.RegisterUserCommand{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": result.UnwrapErr().Error()})
		return
	}

	ctx.JSON(http.StatusCreated, result.Unwrap())
}

func (c *AuthController) Login(ctx *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.loginUserUseCase.Execute(user.LoginUserCommand{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": result.UnwrapErr().Error()})
		return
	}

	ctx.JSON(http.StatusOK, result.Unwrap())
}
