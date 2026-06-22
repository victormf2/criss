package expectations

import (
	"fmt"
	"reflect"

	"github.com/victormf2/criss/test/internal"
)

func (e *expector) ToHaveLength(t internal.TestingT, length int) {
	t.Helper()

	actual := e.value
	actualLength, err := getLength(actual)
	if err != nil {
		t.Fatalf(err.Error())
	}

	if actualLength != length {
		t.Fatalf("expected length to be %d, but got %d", length, actualLength)
	}

}

func getLength(value any) (int, error) {
	reflectValue := reflect.ValueOf(value)

	if reflectValue.Kind() == reflect.Pointer {
		reflectValue = reflectValue.Elem()
	}

	if !reflectValue.IsValid() {
		return 0, nil
	}

	switch reflectValue.Kind() {
	case reflect.Array:
		fallthrough
	case reflect.Chan:
		fallthrough
	case reflect.Map:
		fallthrough
	case reflect.Slice:
		fallthrough
	case reflect.String:
		return reflectValue.Len(), nil
	default:
		return 0, fmt.Errorf("value must be an array, chan, map, slice, string or a pointer to any of those types")
	}
}
