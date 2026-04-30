package controllers

import (
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"knowledge-base/application/user"

	domainUser "knowledge-base/domain/user"

	"github.com/disintegration/imaging"
	"github.com/gin-gonic/gin"
)

type AuthController struct {
	registerUserUseCase *user.RegisterUserUseCase
	loginUserUseCase    *user.LoginUserUseCase
	userRepository      user.UserRepository
}

func NewAuthController(registerUserUseCase *user.RegisterUserUseCase, loginUserUseCase *user.LoginUserUseCase, userRepository user.UserRepository) *AuthController {
	return &AuthController{
		registerUserUseCase: registerUserUseCase,
		loginUserUseCase:    loginUserUseCase,
		userRepository:      userRepository,
	}
}

func (c *AuthController) Register(ctx *gin.Context) {
	email := ctx.PostForm("email")
	password := ctx.PostForm("password")
	name := ctx.PostForm("name")

	if email == "" || password == "" || name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "缺少必要参数"})
		return
	}

	result, err := c.registerUserUseCase.Execute(user.RegisterUserCommand{
		Email:    email,
		Password: password,
		Name:     name,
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

	var avatarPath string
	file, header, err := ctx.Request.FormFile("avatar")
	if err == nil && file != nil {
		defer file.Close()

		ext := strings.ToLower(filepath.Ext(header.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "只支持 JPG/JPEG/PNG 格式的图片"})
			return
		}

		uploadDir := "./uploads/" + data.UserID + "/avatars"
		if err := os.MkdirAll(uploadDir, 0755); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "创建目录失败"})
			return
		}

		avatarFileName := "avatar" + ext
		avatarPath = "/api/users/avatar/" + data.UserID + "/" + ext[1:]
		fullPath := uploadDir + "/" + avatarFileName

		var img image.Image
		if ext == ".png" {
			img, err = png.Decode(file)
		} else {
			img, err = jpeg.Decode(file)
		}
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "图片解码失败"})
			return
		}

		img = imaging.Resize(img, 200, 200, imaging.Lanczos)

		outFile, err := os.Create(fullPath)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "保存图片失败"})
			return
		}
		defer outFile.Close()

		if ext == ".png" {
			err = png.Encode(outFile, img)
		} else {
			err = jpeg.Encode(outFile, img, &jpeg.Options{Quality: 90})
		}
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "编码图片失败"})
			return
		}

		u, err := c.userRepository.FindByID(domainUser.UserIdFromValue(data.UserID))
		if err == nil && u != nil {
			*u = u.UpdateAvatarPath(&avatarPath)
			c.userRepository.Update(*u)
		}
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"id":     data.UserID,
			"email":  data.Email,
			"name":   data.Name,
			"avatar": avatarPath,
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
				"id":     data.UserID,
				"email":  data.Email,
				"name":   data.Name,
				"avatar": data.Avatar,
			},
			"token": data.Token,
		},
	})
}
