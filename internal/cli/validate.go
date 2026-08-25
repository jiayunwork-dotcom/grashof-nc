package cli

import (
	"fmt"
	"strconv"

	"grashof-nc/internal/nc"
)

func parseFloat(text, label string) (float64, error) {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number, got %q", label, text)
	}
	return value, nil
}

func validateInput(in nc.Input) error {
	return nc.ValidateInput(in)
}

func validateFluids(f nc.Fluids) error {
	return nc.ValidateFluids(f)
}

func requirePositive(value float64, label string) error {
	if value <= 0 {
		return fmt.Errorf("%s must be positive, got %g", label, value)
	}
	return nil
}

func normalize(text string) string {
	if len(text) > 0 && text[0] == '"' {
		if parsed, err := strconv.Unquote(text); err == nil {
			return parsed
		}
	}
	return text
}
