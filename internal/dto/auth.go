package dto

import (
	"time"
)

type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100" minLength:"2" maxLength:"100" example:"Ada Lovelace"`
	Email    string `json:"email" binding:"required,email,max=255" format:"email" maxLength:"255" example:"ada@example.com"`
	Password string `json:"password" binding:"required,min=8,max=72" format:"password" minLength:"8" maxLength:"72" writeOnly:"true" doc:"Maximum 72 UTF-8 bytes"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255" format:"email" maxLength:"255" example:"ada@example.com"`
	Password string `json:"password" binding:"required,max=72" format:"password" minLength:"1" maxLength:"72" writeOnly:"true"`
}

type UserResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type AuthResponse struct {
	AccessToken string       `json:"access_token" doc:"JWT for the Authorization header"`
	TokenType   string       `json:"token_type" enum:"Bearer"`
	ExpiresIn   int          `json:"expires_in" doc:"Token lifetime in seconds"`
	User        UserResponse `json:"user"`
}
