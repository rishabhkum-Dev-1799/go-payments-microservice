package apperr

import (
	"errors"
	"maps"
	"slices"
	"strings"
)

var (
	ErrNotFound = errors.New("not found")
	// variable for the conflict error
	ErrConflict = errors.New("conflict")
)

type ValidationError struct {
	Fields map[string]string
}

// Add : Function helps to add one field and its problem in the fields map ...r
func (v *ValidationError) Add(field string, problem string) {
	if len(v.Fields) == 0 {
		v.Fields = make(map[string]string)
	}
	v.Fields[field] = problem
}

// Err : Function return the instance of the Validation Error object
func (v *ValidationError) Err() error {
	if len(v.Fields) == 0 {
		return nil
	}
	return v
}

// A Struct will become the implementation of the error interface if it implements the Error function ...r
func (v *ValidationError) Error() string {
	fields := slices.Sorted(maps.Keys(v.Fields))
	return "validation error:" + strings.Join(fields, ", ")
}
