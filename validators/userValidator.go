package validators

import (
	"auth_user/config"
	"auth_user/helper"
	"auth_user/schemas"
	"errors"
	"regexp"
	"strings"
)

func ValidateRegister(req *schemas.RegisterUser) error {
	if req == nil {
		return errors.New("Request is empty")
	}

	switch {
	case strings.TrimSpace(req.Name) == "":
		return errors.New("Name is required")
	case len(req.Name) < 3:
		return errors.New("Name must be at least 3 characters")

	case strings.TrimSpace(req.Surname) == "":
		return errors.New("Surname is required")
	case len(req.Surname) < 3:
		return errors.New("Surname must be at least 3 characters")

	case strings.TrimSpace(req.Address) == "":
		return errors.New("Address is required")
	case len(req.Address) < 4:
		return errors.New("Address must be at least 4 characters")

	case strings.TrimSpace(req.Phone) == "":
		return errors.New("Phone is required")
	case !regexp.MustCompile(`^(\+998)[0-9]{9}$`).MatchString(req.Phone):
		return errors.New("Invalid Uzbekistan phone number format")

	case strings.TrimSpace(req.Email) == "":
		return errors.New("Email is required")
	case !regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`).MatchString(req.Email):
		return errors.New("Invalid email format")
	case !helper.IsEmailUnique(config.DB, req.Email):
		return errors.New("Email already exists")

	case strings.TrimSpace(req.Password) == "":
		return errors.New("Password is required")
	case len(req.Password) < 6:
		return errors.New("Password must be at least 6 characters")
	case !helper.HasNumber(req.Password):
		return errors.New("Password must contain at least 1 number")
	case !helper.HasUpper(req.Password):
		return errors.New("Password must contain at least 1 uppercase letter")
	}

	return nil
}

func ValidateLogin(req *schemas.LoginUser) error {
	if req == nil {
		return errors.New("Request is empty")
	}

	switch {
	case strings.TrimSpace(req.Email) == "":
		return errors.New("Email is required")
	case !regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`).MatchString(req.Email):
		return errors.New("Invalid email format")

	case strings.TrimSpace(req.Password) == "":
		return errors.New("Password is required")
	case len(req.Password) < 6:
		return errors.New("Password must be at least 6 characters")
	case !helper.HasNumber(req.Password):
		return errors.New("Password must contain at least 1 number")
	case !helper.HasUpper(req.Password):
		return errors.New("Password must contain at least 1 uppercase letter")
	}

	return nil
}

func ValidateRegisterUpdate(req *schemas.UpdateRegisterUser) error {
	if req == nil {
		return errors.New("Request is empty")
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if len(name) < 3 {
			return errors.New("Name must be at least 3 characters")
		}
	}

	if req.Surname != nil {
		surname := strings.TrimSpace(*req.Surname)
		if len(surname) < 3 {
			return errors.New("Surname must be at least 3 characters")
		}
	}

	if req.Address != nil {
		address := strings.TrimSpace(*req.Address)
		if len(address) < 4 {
			return errors.New("Address must be at least 4 characters")
		}
	}

	if req.Phone != nil {
		phone := strings.TrimSpace(*req.Phone)
		if !regexp.MustCompile(`^(\+998)[0-9]{9}$`).MatchString(phone) {
			return errors.New("Invalid Uzbekistan phone number format")
		}
	}

	if req.Email != nil {
		email := strings.TrimSpace(*req.Email)
		if !regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`).MatchString(email) {
			return errors.New("Invalid email format")
		}

	}

	if req.Password != nil {
		password := strings.TrimSpace(*req.Password)
		if password == "" {
			return errors.New("Password cannot be empty")
		}
		if len(password) < 6 {
			return errors.New("Password must be at least 6 characters")
		}
		if !helper.HasNumber(password) {
			return errors.New("Password must contain at least 1 number")
		}
		if !helper.HasUpper(password) {
			return errors.New("Password must contain at least 1 uppercase letter")
		}
	}

	return nil
}
