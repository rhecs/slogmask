package slogmask

import (
	"reflect"
	"strings"
)

func jsonFieldName(field reflect.StructField) (string, bool) {
	tag := field.Tag.Get("json")
	if tag == "-" {
		return "", false
	}
	if tag != "" {
		name := strings.Split(tag, ",")[0]
		if name != "" {
			return name, true
		}
	}
	return field.Name, true
}
