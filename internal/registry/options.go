package registry

import "fmt"

type Option struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Default      any    `json:"default"`
	Help         string `json:"help"`
	RequireValue bool   `json:"require_value,omitempty"`
	Decimal      bool   `json:"-"`
}

func Flag[T string | bool | int | int64 | float64](name string, value T, help string) Option {
	return Option{Name: name, Type: fmt.Sprintf("%T", value), Default: value, Help: help}
}

func BoolValueFlag(name string, value bool, help string) Option {
	option := Flag(name, value, help)
	option.RequireValue = true
	return option
}

func DecimalFlag[T int | int64](name string, value T, help string) Option {
	option := Flag(name, value, help)
	option.Decimal = true
	return option
}

func (in Input) Flag(key, fallback string) string {
	if value := in.Flags[key]; value != "" {
		return value
	}
	if value := in.defaults[key]; value != "" {
		return value
	}
	return fallback
}
