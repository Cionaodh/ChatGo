package logger

import (
	"fmt"
	"go.uber.org/zap"
)

type Logger struct {
	*zap.SugaredLogger
}

func GetLogger() (*Logger, error) {

	conf := &zap.Config{
		Level:            zap.NewAtomicLevelAt(zap.DebugLevel),
		Development:      true,
		Encoding:         "console",
		EncoderConfig:    zap.NewDevelopmentEncoderConfig(),
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stderr"},
	}
	log, err := conf.Build()
	if err != nil {
		return nil, fmt.Errorf("GetLogger error build a logger: %w", err)
	}

	return &Logger{log.Sugar()}, nil
}
