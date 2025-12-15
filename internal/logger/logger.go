package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/tikimcrzx723/crzx-eccomerce/internal/config"
)

func New() zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339
	ginMode := config.GetString("GIN_MODE", "debug")

	if ginMode == "release" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339})
	}

	return log.Logger
}
