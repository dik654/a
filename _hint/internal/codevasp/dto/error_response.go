package dto

type ErrorResponse struct {
	ErrorType string `json:"errorType"`
	ErrorMsg  string `json:"errorMsg"`
}
