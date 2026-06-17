package main

import (
	"os"

	"github.com/HugoQwQ/darkness/builder"
	"github.com/HugoQwQ/darkness/config"
	"github.com/HugoQwQ/darkness/utils"
	"github.com/phuslu/log"
)

func main() {
	if log.IsTerminal(os.Stderr.Fd()) {
		log.DefaultLogger = log.Logger{
			TimeFormat: "15:04:05",
			Caller:     1,
			Writer: &log.ConsoleWriter{
				ColorOutput:    true,
				QuoteString:    true,
				EndWithMessage: true,
			},
		}
	}

	log.Info().Msg("Loading config..")
	err := config.LoadConfig()
	if err != nil {
		log.Error().Str("err", err.Error()).Msg("Config load failed")
		return
	}

	cleanErr := utils.ClearOutput()
	if cleanErr != nil {
		log.Error().Str("err", cleanErr.Error()).Msg("Err")
		return
	} else {
		log.Info().Msg("Cleared output folder.")
	}

	if err := builder.BuildAll(); err != nil {
		log.Error().Str("err", err.Error()).Msg("Build failed")
	}
}