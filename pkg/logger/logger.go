package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

var log zerolog.Logger

func Init(level, format string) {
	var output zerolog.ConsoleWriter

	if format == "console" {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	} else {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
			NoColor:    true,
		}
	}

	log = zerolog.New(output).With().Timestamp().Logger()

	switch level {
	case "debug":
		log = log.Level(zerolog.DebugLevel)
	case "info":
		log = log.Level(zerolog.InfoLevel)
	case "warn":
		log = log.Level(zerolog.WarnLevel)
	case "error":
		log = log.Level(zerolog.ErrorLevel)
	case "fatal":
		log = log.Level(zerolog.FatalLevel)
	default:
		log = log.Level(zerolog.InfoLevel)
	}
}

// New creates a new logger with the given config
func New(cfg interface{}) zerolog.Logger {
	// Accept LogConfig or similar struct
	// For simplicity, initialize with defaults
	if log.GetLevel() == zerolog.Disabled {
		Init("info", "console")
	}
	return log
}

func GetLogger() zerolog.Logger {
	return log
}

func Debug() *zerolog.Event {
	return log.Debug()
}

func Info() *zerolog.Event {
	return log.Info()
}

func Warn() *zerolog.Event {
	return log.Warn()
}

func Error() *zerolog.Event {
	return log.Error()
}

func Fatal() *zerolog.Event {
	return log.Fatal()
}

func WithField(key string, value interface{}) *zerolog.Event {
	l := log.With().Fields(map[string]interface{}{key: value}).Logger()
	return l.Info()
}

func WithFields(fields map[string]interface{}) *zerolog.Event {
	l := log.With().Fields(fields).Logger()
	return l.Info()
}