package log

import (
	"io"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
)

type LogProvider interface {
	GetLogger(name string) *zerolog.Logger
}

type LogConfig struct {
	Level     string `jsonschema:"enum=trace,enum=debug,enum=info,enum=warn,enum=error,enum=fatal,enum=panic,enum=disabled"`
	SubLevels map[string]string
	UnixTime  bool
	Stack     bool
	Output    string `jsonschema:"enum=stdout,enum=stderr,enum=file"`
	FilePath  string
	Pretty    bool
}

type LogService struct {
	baseLogger *zerolog.Logger
	subLevels  map[string]zerolog.Level
	loggerMap  map[string]*zerolog.Logger
	closer     io.Closer
}

// type LogProvider interface {}

func NewLogService(config *LogConfig) (*LogService, error) {
	if config.UnixTime {
		zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	}
	if config.Stack {
		zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	}
	var output io.Writer = os.Stderr
	var closer io.Closer
	if config.Output == "stdout" {
		output = os.Stdout
	}
	if config.Output == "file" {
		file, err := os.OpenFile(config.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, err
		}
		output = file
		closer = file
	}
	if config.Pretty {
		output = zerolog.ConsoleWriter{Out: output}
	}
	logger := zerolog.New(output)
	level, err := zerolog.ParseLevel(config.Level)
	if err != nil {
		if closer != nil {
			closer.Close()
		}
		return nil, err
	}
	logger = logger.Level(level)

	subLevels := make(map[string]zerolog.Level)
	for name, level := range config.SubLevels {
		subLevels[name], err = zerolog.ParseLevel(level)
		if err != nil {
			if closer != nil {
				closer.Close()
			}
			return nil, err
		}
	}

	return &LogService{
		baseLogger: &logger,
		subLevels:  subLevels,
		loggerMap:  make(map[string]*zerolog.Logger),
		closer:     closer,
	}, nil
}

func (s *LogService) Close() error {
	if s.closer != nil {
		return s.closer.Close()
	}
	return nil
}

func (s *LogService) GetLogger(name string) *zerolog.Logger {
	if logger, ok := s.loggerMap[name]; ok {
		return logger
	}
	logger := s.baseLogger.With().Str("name", name).Logger()

	if level, ok := s.subLevels[name]; ok {
		logger = logger.Level(level)
	}

	s.loggerMap[name] = &logger
	return &logger
}

func NoLevel(logger zerolog.Logger, level zerolog.Level) zerolog.Logger {
	return logger.Hook(NewNoLevelHook(logger.GetLevel(), level))
}

type NoLevelHook struct {
	minLevel zerolog.Level
	level    zerolog.Level
}

func NewNoLevelHook(minLevel zerolog.Level, level zerolog.Level) *NoLevelHook {
	return &NoLevelHook{minLevel: minLevel, level: level}
}

func (n NoLevelHook) Run(e *zerolog.Event, level zerolog.Level, _ string) {
	if n.minLevel > n.level {
		e.Discard()
		return
	}

	if level == zerolog.NoLevel {
		e.Str("level", n.level.String())
	}
}
