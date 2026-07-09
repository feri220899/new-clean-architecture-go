package validator

import "github.com/go-playground/validator/v10"

var v = validator.New()

// Validate menjalankan validasi struct berdasarkan tag `validate:"..."`.
func Validate(s interface{}) error {
	return v.Struct(s)
}
