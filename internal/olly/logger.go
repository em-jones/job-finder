package olly

import (
	"github.com/agoda-com/opentelemetry-logs-go/sdk/logs"
	"go.uber.org/zap"
)

type LoggerField = zap.Field

type AppLogger struct {
	zap.Logger
}

func NewAppLogger(p *logs.LoggerProvider) (*AppLogger, error) {
	return nil, nil
}

func (l *AppLogger) Info(msg string, fields ...LoggerField) {
	l.Logger.Info(msg, fields...)
}

func (l *AppLogger) Error(msg string, fields ...LoggerField) {
	l.Logger.Error(msg, fields...)
}

func (l *AppLogger) Debug(msg string, fields ...LoggerField) {
	l.Logger.Debug(msg, fields...)
}

func (l *AppLogger) Warn(msg string, fields ...LoggerField) {
	l.Logger.Warn(msg, fields...)
}
