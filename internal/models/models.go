package models

import (
	"time"
)

// User representa um cliente ou administrador
type User struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      string    `json:"role"` // "admin" ou "customer"
	CreatedAt time.Time `json:"created_at"`
}

// Product representa um produto do e-commerce
type Product struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	CategoryID  uint      `json:"category_id"`
	ImageURL    string    `json:"image_url"`
	CreatedAt   time.Time `json:"created_at"`
}

// SiteConfig representa as partes principais do site (banners, seções, etc)
type SiteConfig struct {
	ID        uint      `json:"id"`
	Key       string    `json:"key"`   // ex: "hero_banner", "footer_text"
	Value     string    `json:"value"` // conteúdo em texto ou JSON
	Type      string    `json:"type"`  // "text", "image_url", "json"
	UpdatedAt time.Time `json:"updated_at"`
}

// LoginRequest estrutura para receber dados de login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse estrutura para retornar o token
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
