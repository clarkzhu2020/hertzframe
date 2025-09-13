package validation

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// Validator handles validation of structs and data
type Validator struct {
	errors map[string][]string
}

// ValidationRule represents a validation rule
type ValidationRule struct {
	Field string
	Rules []string
	Value interface{}
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	return &Validator{
		errors: make(map[string][]string),
	}
}

// Validate validates a struct based on validation tags
func (v *Validator) Validate(data interface{}) bool {
	v.errors = make(map[string][]string)

	val := reflect.ValueOf(data)
	typ := reflect.TypeOf(data)

	// Handle pointer types
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
		typ = typ.Elem()
	}

	if val.Kind() != reflect.Struct {
		v.addError("validation", "data must be a struct")
		return false
	}

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := val.Field(i)

		// Get validation tag
		tag := field.Tag.Get("validate")
		if tag == "" {
			continue
		}

		// Parse and apply rules
		rules := strings.Split(tag, "|")
		v.validateField(field.Name, fieldValue.Interface(), rules)
	}

	return len(v.errors) == 0
}

// validateField validates a single field with given rules
func (v *Validator) validateField(fieldName string, value interface{}, rules []string) {
	for _, rule := range rules {
		rule = strings.TrimSpace(rule)
		if rule == "" {
			continue
		}

		// Parse rule parameters
		parts := strings.Split(rule, ":")
		ruleName := parts[0]
		var params []string
		if len(parts) > 1 {
			params = strings.Split(parts[1], ",")
		}

		if !v.applyRule(fieldName, value, ruleName, params) {
			// Rule failed, error has been added
		}
	}
}

// applyRule applies a specific validation rule
func (v *Validator) applyRule(fieldName string, value interface{}, ruleName string, params []string) bool {
	switch ruleName {
	case "required":
		return v.validateRequired(fieldName, value)
	case "email":
		return v.validateEmail(fieldName, value)
	case "min":
		if len(params) > 0 {
			min, _ := strconv.Atoi(params[0])
			return v.validateMin(fieldName, value, min)
		}
	case "max":
		if len(params) > 0 {
			max, _ := strconv.Atoi(params[0])
			return v.validateMax(fieldName, value, max)
		}
	case "numeric":
		return v.validateNumeric(fieldName, value)
	case "alpha":
		return v.validateAlpha(fieldName, value)
	case "alpha_num":
		return v.validateAlphaNumeric(fieldName, value)
	case "url":
		return v.validateURL(fieldName, value)
	case "in":
		return v.validateIn(fieldName, value, params)
	}

	return true
}

// validateRequired checks if field is not empty
func (v *Validator) validateRequired(fieldName string, value interface{}) bool {
	if value == nil {
		v.addError(fieldName, "field is required")
		return false
	}

	val := reflect.ValueOf(value)
	switch val.Kind() {
	case reflect.String:
		if val.String() == "" {
			v.addError(fieldName, "field is required")
			return false
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		if val.Len() == 0 {
			v.addError(fieldName, "field is required")
			return false
		}
	}

	return true
}

// validateEmail checks if field is a valid email
func (v *Validator) validateEmail(fieldName string, value interface{}) bool {
	str, ok := value.(string)
	if !ok {
		v.addError(fieldName, "field must be a string")
		return false
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(str) {
		v.addError(fieldName, "field must be a valid email address")
		return false
	}

	return true
}

// validateMin checks minimum length/value
func (v *Validator) validateMin(fieldName string, value interface{}, min int) bool {
	val := reflect.ValueOf(value)

	switch val.Kind() {
	case reflect.String:
		if len(val.String()) < min {
			v.addError(fieldName, fmt.Sprintf("field must be at least %d characters", min))
			return false
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if val.Int() < int64(min) {
			v.addError(fieldName, fmt.Sprintf("field must be at least %d", min))
			return false
		}
	case reflect.Slice, reflect.Array:
		if val.Len() < min {
			v.addError(fieldName, fmt.Sprintf("field must have at least %d items", min))
			return false
		}
	}

	return true
}

// validateMax checks maximum length/value
func (v *Validator) validateMax(fieldName string, value interface{}, max int) bool {
	val := reflect.ValueOf(value)

	switch val.Kind() {
	case reflect.String:
		if len(val.String()) > max {
			v.addError(fieldName, fmt.Sprintf("field must not exceed %d characters", max))
			return false
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if val.Int() > int64(max) {
			v.addError(fieldName, fmt.Sprintf("field must not exceed %d", max))
			return false
		}
	case reflect.Slice, reflect.Array:
		if val.Len() > max {
			v.addError(fieldName, fmt.Sprintf("field must not have more than %d items", max))
			return false
		}
	}

	return true
}

// validateNumeric checks if field is numeric
func (v *Validator) validateNumeric(fieldName string, value interface{}) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	case string:
		str := value.(string)
		if _, err := strconv.ParseFloat(str, 64); err != nil {
			v.addError(fieldName, "field must be numeric")
			return false
		}
		return true
	default:
		v.addError(fieldName, "field must be numeric")
		return false
	}
}

// validateAlpha checks if field contains only alphabetic characters
func (v *Validator) validateAlpha(fieldName string, value interface{}) bool {
	str, ok := value.(string)
	if !ok {
		v.addError(fieldName, "field must be a string")
		return false
	}

	alphaRegex := regexp.MustCompile(`^[a-zA-Z]+$`)
	if !alphaRegex.MatchString(str) {
		v.addError(fieldName, "field must contain only alphabetic characters")
		return false
	}

	return true
}

// validateAlphaNumeric checks if field contains only alphanumeric characters
func (v *Validator) validateAlphaNumeric(fieldName string, value interface{}) bool {
	str, ok := value.(string)
	if !ok {
		v.addError(fieldName, "field must be a string")
		return false
	}

	alphaNumRegex := regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	if !alphaNumRegex.MatchString(str) {
		v.addError(fieldName, "field must contain only alphanumeric characters")
		return false
	}

	return true
}

// validateURL checks if field is a valid URL
func (v *Validator) validateURL(fieldName string, value interface{}) bool {
	str, ok := value.(string)
	if !ok {
		v.addError(fieldName, "field must be a string")
		return false
	}

	urlRegex := regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`)
	if !urlRegex.MatchString(str) {
		v.addError(fieldName, "field must be a valid URL")
		return false
	}

	return true
}

// validateIn checks if field value is in allowed list
func (v *Validator) validateIn(fieldName string, value interface{}, allowed []string) bool {
	str := fmt.Sprintf("%v", value)

	for _, allow := range allowed {
		if str == strings.TrimSpace(allow) {
			return true
		}
	}

	v.addError(fieldName, fmt.Sprintf("field must be one of: %s", strings.Join(allowed, ", ")))
	return false
}

// addError adds an error message for a field
func (v *Validator) addError(field, message string) {
	if v.errors[field] == nil {
		v.errors[field] = []string{}
	}
	v.errors[field] = append(v.errors[field], message)
}

// GetErrors returns all validation errors
func (v *Validator) GetErrors() map[string][]string {
	return v.errors
}

// GetFirstError returns the first error for a field
func (v *Validator) GetFirstError(field string) string {
	if errs, exists := v.errors[field]; exists && len(errs) > 0 {
		return errs[0]
	}
	return ""
}

// HasErrors returns true if there are validation errors
func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

// ValidateStruct is a helper function to validate a struct
func ValidateStruct(data interface{}) (*Validator, error) {
	validator := NewValidator()
	if !validator.Validate(data) {
		return validator, errors.New("validation failed")
	}
	return validator, nil
}
