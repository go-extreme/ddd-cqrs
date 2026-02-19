package cqrs

import "log"

// Logger defines the interface for logging in CQRS components.
type Logger interface {
	Debug(msg string, fields ...any)
	Info(msg string, fields ...any)
	Error(msg string, fields ...any)
}

// CQRSLogger is a logger that does nothing.
type CQRSLogger struct{}

func (l *CQRSLogger) Debug(msg string, fields ...any) {
	log.Print("[DBUG]", " ", msg, " ", fields)
}
func (l *CQRSLogger) Info(msg string, fields ...any) {
	log.Print("[INFO]", " ", msg, " ", fields)
}
func (l *CQRSLogger) Error(msg string, fields ...any) {
	log.Print("[ERROR]", " ", msg, " ", fields)
}
