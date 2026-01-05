package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	apperrors "todo-api/internal/errors"
	"todo-api/internal/log"
)

func writeError(ctx context.Context, w http.ResponseWriter, err error, logger log.Logger) {
	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) {
		// Untyped error, treat as internal
		logger.Error(ctx, "unexpected error", log.Field{Key: "error", Value: err.Error()})
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{
			Code:    string(apperrors.InternalError),
			Message: "internal server error",
		})
		return
	}

	def, ok := apperrors.Catalog[appErr.Code]
	if !ok {
		// Unknown code, treat as internal but log details
		logger.Error(ctx, "unknown error code", log.Field{Key: "code", Value: appErr.Code})
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Map to response
	w.WriteHeader(def.HTTPStatus)
	json.NewEncoder(w).Encode(ErrorResponse{
		Code:    string(def.Code),
		Message: def.Message,
	})
}
