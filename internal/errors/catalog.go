package errors

import "net/http"

type ErrorCode string

const (
	InvalidTodoTitle     ErrorCode = "INVALID_TODO_TITLE"
	TodoNotFound         ErrorCode = "TODO_NOT_FOUND"
	TodoAlreadyCompleted ErrorCode = "TODO_ALREADY_COMPLETED"
	InternalError        ErrorCode = "INTERNAL_ERROR"
	InvalidRequest       ErrorCode = "INVALID_REQUEST"
)

type ErrorDefinition struct {
	Code       ErrorCode
	Message    string
	HTTPStatus int
}

var Catalog = map[ErrorCode]ErrorDefinition{
	InvalidTodoTitle: {
		Code:       InvalidTodoTitle,
		Message:    "Todo title cannot be empty",
		HTTPStatus: http.StatusBadRequest,
	},
	TodoNotFound: {
		Code:       TodoNotFound,
		Message:    "Todo not found",
		HTTPStatus: http.StatusNotFound,
	},
	TodoAlreadyCompleted: {
		Code:       TodoAlreadyCompleted,
		Message:    "Todo is already completed",
		HTTPStatus: http.StatusConflict,
	},
	InternalError: {
		Code:       InternalError,
		Message:    "Internal server error",
		HTTPStatus: http.StatusInternalServerError,
	},
	InvalidRequest: {
		Code:       InvalidRequest,
		Message:    "Invalid request format",
		HTTPStatus: http.StatusBadRequest,
	},
}
