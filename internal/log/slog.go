package log

import (
	"context"
	"log/slog"
	"os"
)

type SlogAdapter struct {
	logger *slog.Logger
}

func NewSlogLogger() *SlogAdapter {
	handler := slog.NewJSONHandler(os.Stdout, nil)
	return &SlogAdapter{
		logger: slog.New(handler),
	}
}

func (s *SlogAdapter) Info(ctx context.Context, msg string, fields ...Field) {
	s.logger.InfoContext(ctx, msg, s.toSlogAttrs(fields)...)
}

func (s *SlogAdapter) Error(ctx context.Context, msg string, fields ...Field) {
	s.logger.ErrorContext(ctx, msg, s.toSlogAttrs(fields)...)
}

func (s *SlogAdapter) With(fields ...Field) Logger {
	return &SlogAdapter{
		logger: s.logger.With(s.toSlogAttrs(fields)...),
	}
}

func (s *SlogAdapter) toSlogAttrs(fields []Field) []any {
	attrs := make([]any, len(fields))
	for i, f := range fields {
		attrs[i] = slog.Any(f.Key, f.Value)
	}
	return attrs
}
