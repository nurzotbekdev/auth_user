package api

import (
	"auth_user/controllers"
	"auth_user/models"
	"auth_user/schemas"
	"auth_user/services"
	"auth_user/tests/mocks"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestUpdateProfile_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	mockService := &mocks.UserServiceMock{
		EditMyProfileFunc: func(userID uint, data schemas.UpdateRegisterUser) error {
			return nil
		},
	}

	controller := controllers.NewUserController(mockService)
	r.PUT("/profile", func(c *gin.Context) {
		c.Set("user", models.User{
			Model: gorm.Model{
				ID: 1,
			},
		})
		controller.UpdateProfile(c)
	})

	body := `{
		"name": "Ali",
		"surname": "Valiyev"
	}`

	req, _ := http.NewRequest(http.MethodPut, "/profile", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "User data update successful")
}

func TestUpdateProfile_NoUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.Default()

	mockService := &mocks.UserServiceMock{}
	controller := controllers.NewUserController(mockService)

	r.PUT("/profile", controller.UpdateProfile)

	req, _ := http.NewRequest(http.MethodPut, "/profile", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestUpdateProfile_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.Default()

	mockService := &mocks.UserServiceMock{}
	controller := controllers.NewUserController(mockService)

	r.PUT("/profile", func(c *gin.Context) {
		c.Set("user", models.User{Model: gorm.Model{
			ID: 1,
		}})
		controller.UpdateProfile(c)
	})

	req, _ := http.NewRequest(http.MethodPut, "/profile", strings.NewReader("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateProfile_NoFields(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.Default()

	mockService := &mocks.UserServiceMock{
		EditMyProfileFunc: func(userID uint, data schemas.UpdateRegisterUser) error {
			return services.ErrNoFieldsToUpdate
		},
	}

	controller := controllers.NewUserController(mockService)

	r.PUT("/profile", func(c *gin.Context) {
		c.Set("user", models.User{Model: gorm.Model{
			ID: 1,
		}})
		controller.UpdateProfile(c)
	})

	body := `{}`
	req, _ := http.NewRequest(http.MethodPut, "/profile", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
