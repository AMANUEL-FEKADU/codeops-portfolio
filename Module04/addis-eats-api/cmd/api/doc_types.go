package main

import (
	
	"github.com/Amanuel-Fekadu/codeops-portfolio/Module04/addis-eats-api/internal/menu"
	"github.com/Amanuel-Fekadu/codeops-portfolio/Module04/addis-eats-api/internal/order"

	
)

type DishListResponse struct {
	Data []menu.Dish    `json:"data"`
	Meta map[string]any `json:"meta"`
}

type DishResponse struct {
	Data menu.Dish `json:"data"`
}

type OrderResponse struct {
	Data order.Order `json:"data"`
}

type ErrorResponse struct {
	Error map[string]string `json:"error"`
}

type ValidationErrorResponse struct {
	Error map[string]any `json:"error"`
}
