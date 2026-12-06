package validator

import (
	"fmt"
	"strings"
)

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

type Validator struct {
	Errors []*ValidationError
}

func (v *Validator) AddError(field, message string) {
	v.Errors = append(v.Errors, &ValidationError{
		Field:   field,
		Message: message,
	})
}

func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

func (v *Validator) Error() string {
	messages := make([]string, 0, len(v.Errors))

	for _, err := range v.Errors {
		messages = append(messages, err.Error())
	}

	return strings.Join(messages, "; ")
}
func (v *Validator) Check(condition bool, field, message string) {
	if !condition {
		v.AddError(field, message)
	}
}
