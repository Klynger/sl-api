package validator

import (
	"reflect"
	"regexp"
	"strings"

	// The "timezone" rule looks names up in the time zone database. Embedding a
	// copy keeps it working on images that do not ship one.
	_ "time/tzdata"

	"github.com/go-playground/validator/v10"
)

const alphaSpaceRegexString = "^[a-zA-Z ]+$"

func New() *validator.Validate {
	validate := validator.New()
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	validate.RegisterValidation("alphaspace", isAlphaSpace)

	return validate
}

func isAlphaSpace(fl validator.FieldLevel) bool {
	reg := regexp.MustCompile(alphaSpaceRegexString)
	return reg.MatchString(fl.Field().String())
}
