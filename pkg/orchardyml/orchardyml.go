// Package orchardyml to parse orchard.yml in the project directory
package orchardyml

import (
	"errors"
	"log/slog"
	"os"

	"github.com/goccy/go-yaml"
)

type Y struct {
	ToolHooks map[string]string
}

func LocateParse() Y {
	name := "./orchard.yml"
	b, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return Y{}
	}
	if err != nil {
		slog.Error("could not read file", "err", err)
		return Y{}
	}
	y, err := Parse(b)
	if err != nil {
		slog.Error("could not parse after locating", "err", err)
	}
	return y
}

func Parse(b []byte) (Y, error) {
	y := Y{
		ToolHooks: map[string]string{},
	}
	err := yaml.Unmarshal(b, &y)
	_, hasAll := y.ToolHooks["all"]
	if !hasAll {
		_, hasAll = y.ToolHooks["*"]
	}
	if hasAll {
		return y, ErrHasAll
	}
	return y, err
}

var ErrHasAll = errors.New("err has all")
