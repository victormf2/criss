package other_package

import (
	"time"

	"github.com/victormf2/criss/test/gunit"
	fixtures "github.com/victormf2/criss/test/internal/mock/generator/fixtures"
	"github.com/victormf2/criss/test/internal/mock/generator/fixtures/types"
	alias "github.com/victormf2/criss/test/internal/mock/generator/fixtures/typesalias"
	"github.com/victormf2/criss/test/mock"
)

type MockSomething struct {
	MockEmpty                             mock.MockFunction
	MockSingleParameterNoReturn           mock.MockFunction
	MockMultipleParametersNoReturn        mock.MockFunction
	MockNoParametersSingleReturn          mock.MockFunction
	MockNoParametersMultipleReturns       mock.MockFunction
	MockSingleParameterSingleReturn       mock.MockFunction
	MockMultipleParametersMultipleReturns mock.MockFunction
}

func NewMockSomething() *MockSomething {
	return &MockSomething{
		MockEmpty: mock.NewMockFunction("Empty", func() {
		}),
		MockSingleParameterNoReturn: mock.NewMockFunction("SingleParameterNoReturn", func(_ int) {
		}),
		MockMultipleParametersNoReturn: mock.NewMockFunction("MultipleParametersNoReturn", func(_ []string, _ int) {
		}),
		MockNoParametersSingleReturn: mock.NewMockFunction("NoParametersSingleReturn", func() int {
			var zero0 int
			return zero0
		}),
		MockNoParametersMultipleReturns: mock.NewMockFunction("NoParametersMultipleReturns", func() (int, error) {
			var zero0 int
			var zero1 error
			return zero0, zero1
		}),
		MockSingleParameterSingleReturn: mock.NewMockFunction("SingleParameterSingleReturn", func(_ int) int {
			var zero0 int
			return zero0
		}),
		MockMultipleParametersMultipleReturns: mock.NewMockFunction("MultipleParametersMultipleReturns", func(_ string, _ map[string]int) ([2]float64, error) {
			var zero0 [2]float64
			var zero1 error
			return zero0, zero1
		}),
	}
}

func (_M *MockSomething) Empty() {
	_M.MockEmpty.Call()
}

func (_M *MockSomething) SingleParameterNoReturn(a int) {
	_M.MockSingleParameterNoReturn.Call(a)
}

func (_M *MockSomething) MultipleParametersNoReturn(b []string, c int) {
	_M.MockMultipleParametersNoReturn.Call(b, c)
}

func (_M *MockSomething) NoParametersSingleReturn() int {
	_R := _M.MockNoParametersSingleReturn.Call()
	return gunit.As[int](_R[0])
}

func (_M *MockSomething) NoParametersMultipleReturns() (int, error) {
	_R := _M.MockNoParametersMultipleReturns.Call()
	return gunit.As[int](_R[0]),
		gunit.As[error](_R[1])
}

func (_M *MockSomething) SingleParameterSingleReturn(d int) int {
	_R := _M.MockSingleParameterSingleReturn.Call(d)
	return gunit.As[int](_R[0])
}

func (_M *MockSomething) MultipleParametersMultipleReturns(e string, f map[string]int) ([2]float64, error) {
	_R := _M.MockMultipleParametersMultipleReturns.Call(e, f)
	return gunit.As[[2]float64](_R[0]),
		gunit.As[error](_R[1])
}

func (_M *MockSomething) SpyOn(v fixtures.Something) {
	_M.MockEmpty.Default(v.Empty)
	_M.MockSingleParameterNoReturn.Default(v.SingleParameterNoReturn)
	_M.MockMultipleParametersNoReturn.Default(v.MultipleParametersNoReturn)
	_M.MockNoParametersSingleReturn.Default(v.NoParametersSingleReturn)
	_M.MockNoParametersMultipleReturns.Default(v.NoParametersMultipleReturns)
	_M.MockSingleParameterSingleReturn.Default(v.SingleParameterSingleReturn)
	_M.MockMultipleParametersMultipleReturns.Default(v.MultipleParametersMultipleReturns)
}

var _ fixtures.Something = &MockSomething{}

type MockOtherThing struct {
	MockStdPackageTypes       mock.MockFunction
	MockOtherPackageTypes     mock.MockFunction
	MockPackageTypesWithAlias mock.MockFunction
}

func NewMockOtherThing() *MockOtherThing {
	return &MockOtherThing{
		MockStdPackageTypes: mock.NewMockFunction("StdPackageTypes", func(_ time.Time) time.Time {
			var zero0 time.Time
			return zero0
		}),
		MockOtherPackageTypes: mock.NewMockFunction("OtherPackageTypes", func(_ types.SomeType) types.SomeType {
			var zero0 types.SomeType
			return zero0
		}),
		MockPackageTypesWithAlias: mock.NewMockFunction("PackageTypesWithAlias", func(_ alias.AnotherType) alias.AnotherType {
			var zero0 alias.AnotherType
			return zero0
		}),
	}
}

func (_M *MockOtherThing) StdPackageTypes(in time.Time) time.Time {
	_R := _M.MockStdPackageTypes.Call(in)
	return gunit.As[time.Time](_R[0])
}

func (_M *MockOtherThing) OtherPackageTypes(in types.SomeType) types.SomeType {
	_R := _M.MockOtherPackageTypes.Call(in)
	return gunit.As[types.SomeType](_R[0])
}

func (_M *MockOtherThing) PackageTypesWithAlias(in alias.AnotherType) alias.AnotherType {
	_R := _M.MockPackageTypesWithAlias.Call(in)
	return gunit.As[alias.AnotherType](_R[0])
}

func (_M *MockOtherThing) SpyOn(v fixtures.OtherThing) {
	_M.MockStdPackageTypes.Default(v.StdPackageTypes)
	_M.MockOtherPackageTypes.Default(v.OtherPackageTypes)
	_M.MockPackageTypesWithAlias.Default(v.PackageTypesWithAlias)
}

var _ fixtures.OtherThing = &MockOtherThing{}
