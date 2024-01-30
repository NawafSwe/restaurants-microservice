package logger

import (
	"github.com/sirupsen/logrus"
)

type Logger interface {
	Debug(data map[string]any, args any)
	Info(data map[string]any, args any)
	Warn(data map[string]any, args any)
	Error(data map[string]any, args any)
}

// getConfiguredLogger
// function to config the logger
func getConfiguredLogger() *logrus.Logger {
	l := logrus.New()
	l.SetFormatter(&logrus.JSONFormatter{})
	l.WithFields(logrus.Fields{
		"hostname": "localhost-1",
		"appname":  "restaurants-service",
	})
	l.SetLevel(logrus.DebugLevel)
	return l
}
func NewLogger() Logger {
	return LoggingImpl{logger: getConfiguredLogger()}
}

type LoggingImpl struct {
	logger *logrus.Logger
}

func (l LoggingImpl) Info(data map[string]any, args any) {
	l.logger.WithFields(data).Info(args)
}
func (l LoggingImpl) Warn(data map[string]any, args any) {
	l.logger.WithFields(data).Warn(args)
}
func (l LoggingImpl) Debug(data map[string]any, args any) {
	l.logger.WithFields(data).Debug(args)
}
func (l LoggingImpl) Error(data map[string]any, args any) {
	l.logger.WithFields(data).Error(args)
}
