package validator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	play "github.com/go-playground/validator/v10"
)

func Validate(val interface{}) map[string][]string {
	v := reflect.ValueOf(val)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return map[string][]string{
			"": {"Validate: expected a struct or pointer to struct"},
		}
	}

	validate := play.New()
	if err := validate.Struct(val); err != nil {
		errs := make(map[string][]string)
		var ve play.ValidationErrors
		if errors.As(err, &ve) {
			// reflect.Type for reading tags
			t := reflect.TypeOf(val)
			if t.Kind() == reflect.Ptr {
				t = t.Elem()
			}
			for _, fe := range ve {
				fieldName := fe.StructField()
				fieldTag := ""
				if f, found := t.FieldByName(fieldName); found {
					fieldTag = f.Tag.Get("json")
					if idx := strings.Index(fieldTag, ","); idx != -1 {
						fieldTag = fieldTag[:idx]
					}
				}
				if fieldTag == "" || fieldTag == "-" {
					fieldTag = fieldName
				}

				// Map common validation tags to friendly messages
				var msg string
				switch fe.Tag() {
				case "required":
					msg = "is required"
				case "email":
					msg = "is not a valid email"
				case "min":
					if fe.Kind() == reflect.String {
						msg = fmt.Sprintf("must be at least %s characters", fe.Param())
					} else {
						msg = fmt.Sprintf("must be at least %s", fe.Param())
					}
				case "max":
					if fe.Kind() == reflect.String {
						msg = fmt.Sprintf("must be less than %s characters", fe.Param())
					} else {
						msg = fmt.Sprintf("must be less than %s", fe.Param())
					}
				case "gte":
					msg = fmt.Sprintf("must be greater than %s", fe.Param())
				case "lt":
					msg = fmt.Sprintf("must be less than %s", fe.Param())
				case "len":
					msg = fmt.Sprintf("must be %s characters long", fe.Param())
				case "url":
					msg = "is not a valid url"
				default:
					msg = fe.Error()
				}

				errs[fieldTag] = append(errs[fieldTag], msg)
			}
			return errs
		}

		// Non ValidationErrors
		return map[string][]string{"": {err.Error()}}
	}

	return nil
}
