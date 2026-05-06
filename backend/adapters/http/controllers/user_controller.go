package controllers

import (
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/gin-gonic/gin"
	"knowledge-base/application/user"
	domainUser "knowledge-base/domain/user"
)

type UserController struct {
	userRepository user.UserRepository
}

func NewUserController(userRepository user.UserRepository) *UserController {
	return &UserController{userRepository: userRepository}
}

func (c *UserController) GetProfile(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "未授权"})
		return
	}

	userId := domainUser.UserIdFromValue(userID)

	u, err := c.userRepository.FindByID(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if u == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"success": false, "error": "用户不存在"})
		return
	}

	var avatarPath string
	if u.AvatarPath() != nil {
		avatarPath = *u.AvatarPath()
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"id":     u.ID().Value(),
			"email":  u.Email().Value(),
			"name":   u.Name().Value(),
			"avatar": avatarPath,
		},
	})
}

func (c *UserController) UpdateProfile(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "未授权"})
		return
	}

	userId := domainUser.UserIdFromValue(userID)

	u, err := c.userRepository.FindByID(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if u == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"success": false, "error": "用户不存在"})
		return
	}

	name := ctx.PostForm("name")
	file, header, err := ctx.Request.FormFile("avatar")
	if err != nil && err != http.ErrMissingFile {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "文件上传失败"})
		return
	}

	var avatarPath string
	if file != nil {
		defer file.Close()

		ext := strings.ToLower(filepath.Ext(header.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "只支持 JPG/JPEG/PNG 格式的图片"})
			return
		}

		uploadDir := "./uploads/" + userID + "/avatars"
		if err := os.MkdirAll(uploadDir, 0755); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "创建目录失败"})
			return
		}

		avatarFileName := "avatar" + ext
		avatarPath = "/api/users/avatar/" + userID + "/" + ext[1:]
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
	}

	if name != "" {
		nameObj, err := domainUser.UserNameFromValue(name)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "用户名无效"})
			return
		}
		*u = u.UpdateName(nameObj)
	}

	if avatarPath != "" {
		*u = u.UpdateAvatarPath(&avatarPath)
	}

	err = c.userRepository.Update(*u)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	var responseAvatar string
	if u.AvatarPath() != nil {
		responseAvatar = *u.AvatarPath()
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"id":     u.ID().Value(),
			"email":  u.Email().Value(),
			"name":   u.Name().Value(),
			"avatar": responseAvatar,
		},
	})
}

func (c *UserController) ServeAvatar(ctx *gin.Context) {
	userID := ctx.Param("user_id")
	ext := ctx.Param("ext")

	if userID == "" || ext == "" {
		ctx.Status(http.StatusBadRequest)
		return
	}

	avatarPath := "./uploads/" + userID + "/avatars/avatar." + ext
	if _, err := os.Stat(avatarPath); os.IsNotExist(err) {
		ctx.Status(http.StatusNotFound)
		return
	}

	file, err := os.Open(avatarPath)
	if err != nil {
		ctx.Status(http.StatusInternalServerError)
		return
	}
	defer file.Close()

	contentType := "image/jpeg"
	if ext == "png" {
		contentType = "image/png"
	}

	ctx.Header("Content-Type", contentType)
	io.Copy(ctx.Writer, file)
}