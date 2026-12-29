// Package config parses configuration values into a struct.
// FromFile and FromBytes also accept a non-nil map[string]string or
// a non-nil *map[string]string, allocating the map if necessary.
// Parsed keys overwrite existing entries. Other entries are preserved.
//
// Requirements for configuration struct:
// - A non-nil pointer to the struct must be passed.
// - Fields must be exported. Unexported fields will be ignored.
// - A field can have the `env` tag which defines the key of the value. If no tag provided, the key will be
// the uppercase full path of the field (all the fields names starting root until current field, joined by underscore).
// - The `json` tag will be used for parsing from JSON.
//
// Input sources:
// - environment variables
// - environment variables from files
// - byte array
// - json
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"

	"github.com/andreiavrammsd/config/internal/interpolator"
	"github.com/andreiavrammsd/config/internal/parser"
	"github.com/andreiavrammsd/config/internal/reader"
)

var ErrInvalidConfigType = errors.New("expected a non-nil struct pointer or, for dotenv, a writable map[string]string")

const dotEnvFile string = ".env"

// Config exposes the public API.
type Config struct {
	parse       func(r io.Reader, vars map[string]string) error
	interpolate func(map[string]string)
	read        func(configStruct any, data reader.ValueReader) error
}

// FromFile parses one or more dotenv files into a struct or string map.
// If no file given, uses .env by default.
func (c Config) FromFile(config any, files ...string) error {
	if err := validateDotenvTarget(config); err != nil {
		return err
	}

	if len(files) == 0 {
		files = []string{dotEnvFile}
	}

	vars := make(map[string]string)

	for i := range files {
		file, err := os.Open(files[i])
		if err != nil {
			return fmt.Errorf("%w", err)
		}

		if err = c.parse(file, vars); err != nil {
			file.Close()
			return fmt.Errorf("%w", err)
		}

		file.Close()
	}

	return c.applyDotenv(config, vars)
}

// FromEnv parses config into struct from environment variables.
func (c Config) FromEnv(config any) error {
	if err := validateConfigType(config); err != nil {
		return err
	}

	return c.read(config, func(s *string) string { return os.Getenv(*s) })
}

// FromBytes parses dotenv data into a struct or string map.
func (c Config) FromBytes(config any, input []byte) error {
	if err := validateDotenvTarget(config); err != nil {
		return err
	}

	vars := make(map[string]string)

	if err := c.parse(bytes.NewReader(input), vars); err != nil {
		return err
	}

	return c.applyDotenv(config, vars)
}

// FromJSON parses config into struct from json.
func (c Config) FromJSON(config any, input json.RawMessage) error {
	if err := validateConfigType(config); err != nil {
		return err
	}

	if err := json.Unmarshal(input, config); err != nil {
		return fmt.Errorf("%w", err)
	}

	return nil
}

// New creates the config package instance.
func New() Config {
	return Config{
		parse:       parser.New().Parse,
		interpolate: interpolator.New().Interpolate,
		read:        reader.ReadToStruct,
	}
}

func validateDotenvTarget(config any) error {
	switch config.(type) {
	case map[string]string, *map[string]string:
		if !reflect.ValueOf(config).IsNil() {
			return nil
		}
	}

	return validateConfigType(config)
}

func (c Config) applyDotenv(config any, vars map[string]string) error {
	c.interpolate(vars)

	switch target := config.(type) {
	case map[string]string:
		maps.Copy(target, vars)
	case *map[string]string:
		if *target == nil {
			*target = vars
		} else {
			maps.Copy(*target, vars)
		}
	default:
		return c.read(config, func(s *string) string { return vars[*s] })
	}

	return nil
}

func validateConfigType(config any) error {
	rv := reflect.ValueOf(config)

	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return ErrInvalidConfigType
	}

	return nil
}
