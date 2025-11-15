package dto

import (
	"errors"
	"net/mail"
	"strings"
)

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginResponse struct {
	AccesToken   string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpireIn     int    `json:"expire_in"`
	UserId string `json:"user_id"`
	UserName string `json:"name"`
}

func (in *LoginInput) Normalize() {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Password = strings.TrimSpace(in.Password)
}

func (in *LoginInput) Validate() error {
	in.Normalize()

	
	if in.Email == "" {
		return errors.New("email not empty")
	}
	if _, err := mail.ParseAddress(in.Email); err != nil {
		return errors.New("email must be valid format")
	}

	if in.Password == "" {
		return errors.New("password not empty")
	}
	if len(in.Password) < 6 {
		return errors.New("password at least 6 characters")
	}

	return nil
}

type RefreshTokenInput struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RefreshTokenRespone struct {
	AccesToken string `json:"access_token"`
	ExpireIn   int    `json:"expire_in"`
}

func (in *RefreshTokenInput) Normalize() {
	in.RefreshToken = strings.TrimSpace(in.RefreshToken)
}

func (in *RefreshTokenInput) Validate() error {
	in.Normalize()

	if in.RefreshToken == "" {
		return errors.New("refresh token not empty")
	}

	return nil
}