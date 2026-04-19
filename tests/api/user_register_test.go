package api

import (
	"auth_user/config"
	"auth_user/controllers"
	"auth_user/models"
	"auth_user/tests/mocks"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect test db: " + err.Error())
	}

	if err := db.AutoMigrate(&models.User{}); err != nil {
		panic("failed to migrate test db: " + err.Error())
	}

	return db
}
func TestRegister_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	config.DB = setupTestDB()

	mocksService := &mocks.UserServiceMock{
		SignUpFunc: func(user models.User) error {
			return nil
		},
	}

	controller := controllers.NewUserController(mocksService)
	router := gin.Default()
	router.POST("/register", controller.Register)

	body := map[string]string{
		"name":     "Ali",
		"surname":  "Valiyev",
		"address":  "Tashkent",
		"phone":    "+998901234567",
		"email":    "ali@mail.com",
		"password": "Ali1234",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "User successfully created")
}
func TestRegister_EmailExists(t *testing.T) {
	gin.SetMode(gin.TestMode)

	config.DB = setupTestDB()

	config.DB.Create(&models.User{
		Name:     "Ali",
		Surname:  "Valiyev",
		Address:  "Tashkent",
		Phone:    "+998901234567",
		Email:    "ali@mail.com",
		Password: "Ali1234",
	})

	mocksService := &mocks.UserServiceMock{
		SignUpFunc: func(user models.User) error { return nil },
	}

	controller := controllers.NewUserController(mocksService)
	router := gin.Default()
	router.POST("/register", controller.Register)

	body := map[string]string{
		"name":     "Ali",
		"surname":  "Valiyev",
		"address":  "Tashkent",
		"phone":    "+998901234567",
		"email":    "ali@mail.com",
		"password": "Ali1234",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Email already exists")
}
func TestRegister_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &mocks.UserServiceMock{}

	controller := controllers.NewUserController(mockService)
	router := gin.Default()
	router.POST("/register", controller.Register)

	req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer([]byte(`invalid-json`)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid JSON format")
}
