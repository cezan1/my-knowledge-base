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
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	result, err := c.registerUserUseCase.Execute(user.RegisterUserCommand{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	data := result.Unwrap()
	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"id":    data.UserID,
			"email": data.Email,
			"name":  data.Name,
		},
	})
}

func (c *AuthController) Login(ctx *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	result, err := c.loginUserUseCase.Execute(user.LoginUserCommand{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	data := result.Unwrap()
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"user": gin.H{
				"id":    data.UserID,
				"email": data.Email,
				"name":  data.Name,
			},
			"token": data.Token,
		},
	})
}
