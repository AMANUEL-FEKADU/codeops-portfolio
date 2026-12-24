package main

// General Swagger information, plus the shape of an error response.
//
// @title Addis Eats API
// @version 1.0
// @description Food delivery API for Addis Ababa. All money is integer santim.
// @BasePath /
// @securityDefinitions.apikey bearerAuth
// @in header
// @name Authorization

// ErrorResponse only describes errors for Swagger.
type ErrorResponse struct {
	Error struct {
		Message   string            `json:"message"`
		Fields    map[string]string `json:"fields,omitempty"`
		RequestID string            `json:"request_id"`
	} `json:"error"`
}
