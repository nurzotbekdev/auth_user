package api

import (
	"auth_user/config"
	"auth_user/controllers"
	"auth_user/tests/mocks"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestRefreshToken_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	config.RedisClient = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	r := gin.Default()

	mockService := &mocks.UserServiceMock{
		RefreshAccessTokenFunc: func(refreshToken string) (string, error) {
			return "new_access_token", nil
		},
	}

	controller := controllers.NewUserController(mockService)
	r.POST("/refresh", controller.RefreshToken)

	req, _ := http.NewRequest(http.MethodPost, "/refresh", nil)

	req.AddCookie(&http.Cookie{
		Name:  "RefreshToken",
		Value: "valid_token",
	})

	w := httptest.NewRecorder()

	config.RedisClient.Set(config.Ctx, "valid_token", "1", 0)

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRefreshToken_NoCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.Default()

	mockService := &mocks.UserServiceMock{}
	controller := controllers.NewUserController(mockService)

	r.POST("/refresh", controller.RefreshToken)

	req, _ := http.NewRequest(http.MethodPost, "/refresh", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRefreshToken_NotInRedis(t *testing.T) {
	gin.SetMode(gin.TestMode)

	config.RedisClient = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	r := gin.Default()

	mockService := &mocks.UserServiceMock{}
	controller := controllers.NewUserController(mockService)

	r.POST("/refresh", controller.RefreshToken)

	req, _ := http.NewRequest(http.MethodPost, "/refresh", nil)
	req.AddCookie(&http.Cookie{
		Name:  "RefreshToken",
		Value: "not_exist",
	})

	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
