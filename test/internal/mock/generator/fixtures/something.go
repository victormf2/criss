package fixtures

import (
	"time"

	"github.com/victormf2/criss/test/internal/mock/generator/fixtures/types"
	alias "github.com/victormf2/criss/test/internal/mock/generator/fixtures/typesalias"
)

type Something interface {
	Empty()
	SingleParameterNoReturn(a int)
	MultipleParametersNoReturn(b []string, c int)
	NoParametersSingleReturn() int
	NoParametersMultipleReturns() (int, error)
	SingleParameterSingleReturn(d int) int
	MultipleParametersMultipleReturns(e string, f map[string]int) ([2]float64, error)
}

type OtherThing interface {
	StdPackageTypes(in time.Time) time.Time
	OtherPackageTypes(in types.SomeType) types.SomeType
	PackageTypesWithAlias(in alias.AnotherType) alias.AnotherType
}
