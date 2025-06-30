package database

import (
	"reflect"
)

// structToMap uses reflection to build a map from struct field names to values,
// including only exported fields. If a field is a pointer, it’s only added if non-nil.
func StructToMap(s interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	val := reflect.ValueOf(s)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" { // unexported, skip
			continue
		}
		key := field.Tag.Get("db")
		if key == "" {
			key = field.Name
		}
		fieldVal := val.Field(i)
		if fieldVal.Kind() == reflect.Ptr {
			if fieldVal.IsNil() {
				continue
			}
			result[key] = fieldVal.Elem().Interface()
		} else {
			result[key] = fieldVal.Interface()
		}
	}
	return result
}
