package logger

import (
	"shortener/internal/model"

	"go.uber.org/zap"
)

type Logger struct {
	sl *zap.SugaredLogger
}

func (l *Logger) Log(rl model.RequestLog) {
	l.sl.Infow("request",
		"URI", rl.URI,
		"Method", rl.Method,
		"Status", rl.Status,
		"Size", rl.Size,
		"Duration", rl.Duration,
	)
}

func (l *Logger) Sync() {
	l.sl.Sync()
}

func NewLogger() *Logger {
	l, err := zap.NewDevelopment()
	if err != nil {
		// вызываем панику, если ошибка
		panic(err)
	}
	sugar := l.Sugar()
	// делаем регистратор SugaredLogger
	return &Logger{sugar}
}
