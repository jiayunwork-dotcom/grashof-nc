package nc

import (
	"fmt"
	"math"
)

func ValidateFluids(f Fluids) error {
	if f.Nu <= 0 {
		return fmt.Errorf("kinematic viscosity nu must be positive, got %g", f.Nu)
	}
	if f.Alpha <= 0 {
		return fmt.Errorf("thermal diffusivity alpha must be positive, got %g", f.Alpha)
	}
	if f.K <= 0 {
		return fmt.Errorf("conductivity k must be positive, got %g", f.K)
	}
	if f.Beta <= 0 {
		return fmt.Errorf("beta must be positive, got %g", f.Beta)
	}
	if !finite(f.Beta) || !finite(f.Nu) || !finite(f.Alpha) || !finite(f.K) {
		return fmt.Errorf("fluid properties must be finite")
	}
	return nil
}

func ValidateInput(in Input) error {
	if in.H <= 0 {
		return fmt.Errorf("plate height H must be positive, got %g", in.H)
	}
	if in.TWall <= 0 || in.TInf <= 0 {
		return fmt.Errorf("temperatures must be positive Kelvin")
	}
	if err := ValidateFluids(in.Fluids); err != nil {
		return err
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func requirePositive(value float64, name string) error {
	if value <= 0 {
		return fmt.Errorf("%s must be positive, got %g", name, value)
	}
	return nil
}

func IsValidInput(in Input) bool {
	return ValidateInput(in) == nil
}

func ValidateHeight(value float64) error {
	return requirePositive(value, "H")
}

func ValidateViscosity(value float64) error {
	return requirePositive(value, "nu")
}

func ValidateBeta(value float64) error {
	return requirePositive(value, "beta")
}

func ValidateTemperature(value float64, name string) error {
	if value <= 0 {
		return fmt.Errorf("%s must be positive Kelvin, got %g", name, value)
	}
	return nil
}
