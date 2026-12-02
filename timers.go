package main

import (
	"fmt"
	"strconv"
	"strings"
)

// parseContinuousArgs reads the arguments after the "continuous" command.
// It expects exactly one csv file and optional --min and --max values in seconds.
// Flags can come before or after the csv file and accept "--min 5" or "--min=5" (single dash works too).
func parseContinuousArgs(args []string) (csvFile string, min, max int, err error) {
	min, max = DefaultMinTime, DefaultMaxTime
	var positional []string
	maxSet := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") {
			positional = append(positional, arg)
			continue
		}

		name := strings.TrimLeft(arg, "-")
		value := ""
		hasValue := false
		if eq := strings.Index(name, "="); eq >= 0 {
			name, value, hasValue = name[:eq], name[eq+1:], true
		}
		if name != "min" && name != "max" {
			return "", 0, 0, fmt.Errorf("unknown option %q for continuous. valid options are --min and --max", arg)
		}
		if !hasValue {
			if i+1 >= len(args) {
				return "", 0, 0, fmt.Errorf("--%s requires a number of seconds", name)
			}
			i++
			value = args[i]
		}
		n, convErr := strconv.Atoi(value)
		if convErr != nil {
			return "", 0, 0, fmt.Errorf("--%s must be a whole number of seconds, got %q", name, value)
		}
		if name == "min" {
			min = n
		} else {
			max = n
			maxSet = true
		}
	}

	if len(positional) != 1 {
		return "", 0, 0, fmt.Errorf("continuous requires one argument for the import file (e.g., traffic-generator continuous traffic.csv --min 5 --max 30)")
	}

	// If only --min was given, raise the default max so it stays at least 6x min.
	if !maxSet && max < min*MinMaxRatio {
		max = min * MinMaxRatio
	}

	if err := validateTimers(min, max); err != nil {
		return "", 0, 0, err
	}
	return positional[0], min, max, nil
}

// validateTimers enforces the allowed wait range between sends.
func validateTimers(min, max int) error {
	if min < MinTimeFloor {
		return fmt.Errorf("--min must be at least %d seconds, got %d", MinTimeFloor, min)
	}
	if min > MinTimeCeiling {
		return fmt.Errorf("--min must be no more than %d seconds (5 minutes), got %d", MinTimeCeiling, min)
	}
	if max > MaxTimeCeiling {
		return fmt.Errorf("--max must be no more than %d seconds (60 minutes), got %d", MaxTimeCeiling, max)
	}
	if max < min*MinMaxRatio {
		return fmt.Errorf("--max (%d) must be at least %dx --min (%d), so at least %d seconds", max, MinMaxRatio, min, min*MinMaxRatio)
	}
	return nil
}
