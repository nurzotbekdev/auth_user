package api

import (
	"auth_user/controllers"
	"auth_user/models"
	"auth_user/tests/mocks"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestLogout_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	mockService := &mocks.UserServiceMock{
		EndSessionFunc: func(userID uint, refreshToken string) error {
			return nil
		},
	}

	controller := controllers.NewUserController(mockService)

	r.POST("/logout", func(c *gin.Context) {
		c.Set("user", models.User{
			Model: gorm.Model{
				ID: 1,
			},
		})
		controller.Logout(c)
	})

	req, _ := http.NewRequest(http.MethodPost, "/logout", nil)

	req.AddCookie(&http.Cookie{
		Name:  "RefreshToken",
		Value: "valid_refresh_token",
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Logout successful")
}

func TestLogout_NoUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.Default()

	mockService := &mocks.UserServiceMock{}
	controller := controllers.NewUserController(mockService)

	r.POST("/logout", controller.Logout)

	req, _ := http.NewRequest(http.MethodPost, "/logout", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "User not found")
}

func TestLogout_NoRefreshToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.Default()

	mockService := &mocks.UserServiceMock{}
	controller := controllers.NewUserController(mockService)

	r.POST("/logout", func(c *gin.Context) {
		c.Set("user", models.User{
			Model: gorm.Model{
				ID: 1,
			},
		})
		controller.Logout(c)
	})

	req, _ := http.NewRequest(http.MethodPost, "/logout", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Refresh token not found")
}

func TestLogout_ServiceError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.Default()

	mockService := &mocks.UserServiceMock{
		EndSessionFunc: func(userID uint, refreshToken string) error {
			return errors.New("some internal error")
		},
	}

	controller := controllers.NewUserController(mockService)

	r.POST("/logout", func(c *gin.Context) {
		c.Set("user", models.User{
			Model: gorm.Model{
				ID: 1,
			},
		})
		controller.Logout(c)
	})

	req, _ := http.NewRequest(http.MethodPost, "/logout", nil)
	req.AddCookie(&http.Cookie{
		Name:  "RefreshToken",
		Value: "valid_refresh_token",
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Internal server error")
}
