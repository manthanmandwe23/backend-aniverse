package utils

import (
	"reflect"
	"strings"
)

func ToLowerStructStrings(s interface{}) {
	v := reflect.ValueOf(s).Elem()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if field.Kind() == reflect.String {
			field.SetString(strings.ToLower(field.String()))
		}
	}
}
