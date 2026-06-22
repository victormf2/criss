package expectations

import (
	"reflect"

	"github.com/victormf2/criss/test/internal"
)

func (e *expector) ToBeGreaterThan(t internal.TestingT, expected any) {
	actual := e.value

	reflectActual := reflect.ValueOf(actual)

	inte := reflectActual.Int()
	uinte := reflectActual.Float()

	if uinte < float64(inte) {
	}
}
