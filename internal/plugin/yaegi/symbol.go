package yaegi

import (
	"context"
	"io/fs"
	"os"

	"github.com/rs/zerolog"
	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
	"github.com/xzzpig/rss-go/internal/log"
)

var globalSymbols = make([]interp.Exports, 0)

type YaegiInterpOptions struct {
	Logger zerolog.Logger
	Fs     fs.FS
}

func NewInterpreter(_ context.Context, options YaegiInterpOptions) (*interp.Interpreter, error) {
	i := interp.New(interp.Options{
		GoPath:               ".",
		Env:                  os.Environ(),
		Stdout:               log.NoLevel(options.Logger, zerolog.DebugLevel),
		Stderr:               log.NoLevel(options.Logger, zerolog.ErrorLevel),
		SourcecodeFilesystem: options.Fs,
	})

	err := i.Use(stdlib.Symbols)
	if err != nil {
		return nil, err
	}
	for _, symbols := range globalSymbols {
		err = i.Use(symbols)
		if err != nil {
			return nil, err
		}
	}

	return i, nil
}

func AddYaegiSymbols(symbos interp.Exports) {
	if symbos == nil {
		return
	}
	globalSymbols = append(globalSymbols, symbos)
}
