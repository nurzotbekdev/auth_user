package controllers

import (
	"auth_user/config"
	"auth_user/models"
	"auth_user/schemas"
	"auth_user/services"
	"auth_user/validators"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type UserController struct {
	UserService services.UserService
}

func NewUserController(user services.UserService) *UserController {
	return &UserController{UserService: user}
}

func (user *UserController) Register(ctx *gin.Context) {
	var body schemas.RegisterUser
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON format",
		})
		return
	}

	if err := validators.ValidateRegister(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	newUser := models.User{
		Name:     body.Name,
		Surname:  body.Surname,
		Address:  body.Address,
		Phone:    body.Phone,
		Email:    body.Email,
		Password: body.Password,
	}

	if err := user.UserService.SignUp(newUser); err != nil {
		if errors.Is(err, services.ErrEmailAlreadyExists) {
			ctx.JSON(http.StatusConflict, gin.H{
				"error": services.ErrEmailAlreadyExists.Error(),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Server error while creating user",
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "User successfully created",
	})
}

func (user *UserController) Login(ctx *gin.Context) {
	var body schemas.LoginUser
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON format",
		})
		return
	}

	if err := validators.ValidateLogin(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	accessToken, refreshToken, err := user.UserService.SignIn(body.Email, body.Password)
	if err != nil {
		if errors.Is(err, services.ErrEmailOrPassword) {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": services.ErrEmailOrPassword.Error(),
			})
			return
		}
		if errors.Is(err, services.ErrTokenInvalid) {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": services.ErrTokenInvalid.Error(),
			})
			return
		}
		if errors.Is(err, services.ErrRedis) {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": services.ErrRedis.Error(),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", accessToken, 60*30, "/", "", false, true)
	ctx.SetCookie("RefreshToken", refreshToken, 60*60*24*14, "/", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
	})
}

func (user *UserController) RefreshToken(ctx *gin.Context) {
	refreshToken, err := ctx.Cookie("RefreshToken")
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "Refresh token not found",
		})
		return
	}

	_, err = config.RedisClient.Get(config.Ctx, refreshToken).Result()
	if err == redis.Nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "Refresh token not found in Redis",
		})
		return
	} else if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	newAccessToken, err := user.UserService.RefreshAccessToken(refreshToken)
	if err != nil {
		if errors.Is(err, services.ErrTokenInvalid) {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": services.ErrTokenInvalid.Error(),
			})
			return
		}
		if errors.Is(err, services.ErrUserNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": services.ErrUserNotFound.Error(),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	ctx.SetCookie("Authorization", newAccessToken, 60*30, "/", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{
		"message": "New token created",
	})
}

func (user *UserController) MyProfile(ctx *gin.Context) {
	userData, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not found",
		})
		return
	}
	currentUser := userData.(models.User)

	ctx.JSON(http.StatusOK, gin.H{
		"id":         currentUser.ID,
		"name":       currentUser.Name,
		"surname":    currentUser.Surname,
		"address":    currentUser.Address,
		"phone":      currentUser.Phone,
		"email":      currentUser.Email,
		"created_at": currentUser.CreatedAt,
	})
}

func (user *UserController) UpdateProfile(ctx *gin.Context) {
	userData, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not found",
		})
		return
	}
	currentUser := userData.(models.User)

	var body schemas.UpdateRegisterUser
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON format",
		})
		return
	}

	if err := validators.ValidateRegisterUpdate(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := user.UserService.EditMyProfile(currentUser.ID, body); err != nil {
		if errors.Is(err, services.ErrNoFieldsToUpdate) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": services.ErrNoFieldsToUpdate.Error(),
			})
			return
		}
		if errors.Is(err, services.ErrUserNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": services.ErrUserNotFound.Error(),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "User data update successful",
	})
}

func (user *UserController) Logout(ctx *gin.Context) {
	userData, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not found",
		})
		return
	}
	currentUser := userData.(models.User)

	refreshToken, err := ctx.Cookie("RefreshToken")
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "Refresh token not found",
		})
		return
	}

	if err := user.UserService.EndSession(currentUser.ID, refreshToken); err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": services.ErrUserNotFound.Error(),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	ctx.SetCookie("Authorization", "", -1, "/", "", false, true)
	ctx.SetCookie("RefreshToken", "", -1, "/", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Logout successful",
	})
}
