package dto

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var Validate *validator.Validate

func InitValidator() {
	Validate = validator.New()
}

func FormatValidationError(err error) map[string]string {
	errors := make(map[string]string)

	for _, e := range err.(validator.ValidationErrors) {
		field := e.Field()

		switch e.Tag() {
		case "required":
			errors[field] = "обязательное поле"
		case "min":
			errors[field] = fmt.Sprintf("минимум %s символов", e.Param())
		case "uuid":
			errors[field] = "неверный UUID"
		case "oneof":
			errors[field] = "недопустимое значение"
		default:
			errors[field] = "неверное значение"
		}
	}

	return errors
}
