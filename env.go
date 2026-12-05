package flexenv

import (
	"flag"
	"fmt"
	"os"
	"reflect"
	"strings"
	"unicode"
)

var (
	requiredTags = []string{"name", "desc"}
	flags        = []string{"parseCliArgs", "cliSnakeCase"}
)

// TODO: connect the flexEnv struct to the interface as *flexEnv.
type FlexEnv interface {
	GetEnv(key, defaultVal string) string
	SetEnv(key, value string) error
	CaptureEnv(object any) error
}

// FlexEnv is a flexible environment that allows for pulling environment from CLI args and environment variables. It is designed to be used in testing and development environments where you may want to override environment variables with CLI arguments or other sources.
type flexEnv struct {
	UseCLIArgs   *bool
	CLISnakeCase *bool
	// TODO: Figure out what all is needed here.
}

func NewFlexEnv(UseCLIArgs *bool, CLISnakeCase *bool) FlexEnv {
	return &flexEnv{
		UseCLIArgs:   UseCLIArgs,
		CLISnakeCase: CLISnakeCase,
	}
}

// GetEnv retrieves the value of an environment variable from various sources. Type assertions are not performed here, only in full struct definitions.
func (f *flexEnv) GetEnv(key, defaultVal string) string {
	var value *string
	if *f.UseCLIArgs {
		value = flag.String(key, defaultVal, "")
		flag.Parse()
	}
	if *value == defaultVal {
		env := os.Getenv(key)
		if env != "" {
			value = &env
		}
	}

	return *value
}

// SetEnv sets an environment variable to a given value. It returns an error if the operation fails.
//
// Does not contain any special logic, but allows FlexEnv to have a complete interface. Only can set an environment variable, since setting a CLI argument does not make sense.
func (f *flexEnv) SetEnv(key, value string) error {
	return os.Setenv(key, value)
}

// CaptureEnv captures environment variables according to the struct tags given.
// If a value is not found, and a default value is not provided, an error will be returned. If a default value is provided, it will be used instead of returning an error.
func (f *flexEnv) CaptureEnv(object any) error {
	// TODO: Update to keep track of all missing required fields and return all in a single error message, instgead of returning on the first missing field.
	// Make sure we are dealing with a struct.
	t := reflect.TypeOf(object).Elem()
	if t.Kind() != reflect.Struct {
		return fmt.Errorf("CaptureEnv: expected a struct, got %s", t.Kind())
	}

	// Iterate over the struct fields, parsing the struct tags and setting values accordingly
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("flex")
		tags, err := f.parseTag(tag)
		if err != nil {
			return fmt.Errorf("CaptureEnv: error parsing tag for field %s: %w", field.Name, err)
		}
		// Use the parsed tags to set the field's value
		// Ensure global flags in the struct are given precedence over the struct tags
		var value *string
		if *f.UseCLIArgs || tags["parseCliArgs"] == "true" {
			if !*f.CLISnakeCase || tags["cliSnakeCase"] == "false" {
				// Remove any snake case formatting for CLI argument parsing
				snakeCaseName := f.fromSnakeCase(strings.ToLower(tags["name"]))
				value = flag.String(snakeCaseName, "", "")
			} else {
				value = flag.String(tags["name"], "", "")
			}
			flag.Parse()
		}
		if value == nil || *value == "" { // If cli args did not set, then fall back to environment variables.
			env := os.Getenv(tags["name"])
			if env != "" {
				value = &env
			}
		}
		if value == nil || *value == "" { // If still no value, then fall back to default if provided.
			defaultVal := tags["default"]
			if tags["default"] != "" {
				value = &defaultVal
			} else {
				return fmt.Errorf("CaptureEnv: no value found for field %s and no default provided", field.Name)
			}
		}

		// Set the field's value if possible.
		// TODO: Implement type checking and conversion for different field types (e.g., int, bool, etc.) instead of just setting string values.
		fieldValue := reflect.ValueOf(object).Elem().Field(i)
		if fieldValue.CanSet() {
			fieldValue.SetString(*value)
		} else {
			return fmt.Errorf("CaptureEnv: cannot set value for field %s", field.Name)
		}

	}
	return nil
}

func (f *flexEnv) fromSnakeCase(str string) string {
	finalStr := ""
	parts := strings.Split(str, "_")
	for i, part := range parts {
		if len(part) > 0 && i != 0 {
			r := []rune(part)
			r[0] = unicode.ToUpper(r[0])
			finalStr += string(r)
		}
	}
	return finalStr
}

func (f *flexEnv) parseTag(tag string) (map[string]string, error) {
	tags := make(map[string]string)
	// Split the tag into keys and values
	// TODO: validate that a key with an empty value is processed properly.
	for _, part := range strings.Split(tag, ",") {
		kv := strings.SplitN(part, "=", 2)
		// Flags
		if len(kv) == 1 {
			for _, flag := range flags {
				tags[kv[0]] = "false"
				if kv[0] == flag {
					tags[kv[0]] = "true"
				}
			}
			if tags[kv[0]] == "" {
				return nil, fmt.Errorf("flexenv: unknown flag %s", kv[0])
			}
		} else if len(kv) == 2 { // key-value pairs
			tags[kv[0]] = kv[1]
		} else {
			return nil, fmt.Errorf("flexenv: invalid tag format %s", part)
		}
	}

	// Validate that all required tags are present
	for _, requiredTag := range requiredTags {
		if _, ok := tags[requiredTag]; !ok {
			return nil, fmt.Errorf("flexenv: missing required tag %s", requiredTag)
		}
	}

	return tags, nil
}
