package mocks

import (
	"auth_user/models"
	"auth_user/schemas"
)

type UserServiceMock struct {
	SignUpFunc             func(user models.User) error
	SignInFunc             func(email string, password string) (string, string, error)
	RefreshAccessTokenFunc func(refreshToken string) (string, error)
	EditMyProfileFunc      func(userID uint, data schemas.UpdateRegisterUser) error
	EndSessionFunc         func(userID uint, refreshToken string) error
}

func (m *UserServiceMock) EditMyProfile(userID uint, data schemas.UpdateRegisterUser) error {
	if m.EditMyProfileFunc == nil {
		panic("EditMyProfileFunc not implemented")
	}
	return m.EditMyProfileFunc(userID, data)
}

func (m *UserServiceMock) EndSession(userID uint, refreshToken string) error {
	if m.EndSessionFunc == nil {
		panic("EndSessionFunc not implemented")
	}
	return m.EndSessionFunc(userID, refreshToken)
}

func (m *UserServiceMock) RefreshAccessToken(refreshToken string) (string, error) {
	if m.RefreshAccessTokenFunc == nil {
		panic("RefreshAccessTokenFunc not implemented")
	}
	return m.RefreshAccessTokenFunc(refreshToken)
}

func (m *UserServiceMock) SignIn(email string, password string) (string, string, error) {
	if m.SignInFunc != nil {
		return m.SignInFunc(email, password)
	}
	return "", "", nil
}

func (m *UserServiceMock) SignUp(user models.User) error {
	return m.SignUpFunc(user)
}
