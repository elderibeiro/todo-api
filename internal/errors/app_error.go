package errors

import "fmt"

type AppError struct {
	Code    ErrorCode
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code ErrorCode, err error) *AppError {
	def, ok := Catalog[code]
	msg := string(code)
	if ok {
		msg = def.Message
	}
	
	return &AppError{
		Code:    code,
		Message: msg,
		Err:     err,
	}
}

func NewMsg(code ErrorCode, msg string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: msg,
		Err:     err,
	}
}
