package model

// ResponseError описывает структуру ошибки
type ResponseError struct {
	Error string `json:"error" example:"invalid input body"`
}

// ResponseCreate описывает успешный ответ при создании
type ResponseCreate struct {
	ID     string `json:"id" example:"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"`
	Status string `json:"status" example:"created"`
}
