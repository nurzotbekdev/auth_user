package api

import (
	"auth_user/controllers"
	"auth_user/schemas"
	"auth_user/services"
	"auth_user/tests/mocks"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestLogin_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mocksService := &mocks.UserServiceMock{
		SignInFunc: func(email, password string) (string, string, error) {
			return "access-token", "refresh-token", nil
		},
	}

	controller := controllers.NewUserController(mocksService)
	router := gin.Default()
	router.POST("/login", controller.Login)

	body := schemas.LoginUser{
		Email:    "ali@mail.com",
		Password: "Ali1234",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Login successful")

	assert.NotEmpty(t, w.Result().Cookies())
}

func TestLogin_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &mocks.UserServiceMock{}
	controller := controllers.NewUserController(mockService)

	router := gin.Default()
	router.POST("/login", controller.Login)

	req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer([]byte(`invalid-json`)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid JSON format")
}

func TestLogin_InvalidCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &mocks.UserServiceMock{
		SignInFunc: func(email, password string) (string, string, error) {
			return "", "", services.ErrEmailOrPassword
		},
	}

	controller := controllers.NewUserController(mockService)

	router := gin.Default()
	router.POST("/login", controller.Login)

	body := schemas.LoginUser{
		Email:    "ali@mail.com",
		Password: "Ali1234",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), services.ErrEmailOrPassword.Error())
}

func TestLogin_ValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &mocks.UserServiceMock{}
	controller := controllers.NewUserController(mockService)

	router := gin.Default()
	router.POST("/login", controller.Login)

	body := schemas.LoginUser{
		Email:    "invalid-email",
		Password: "123",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
