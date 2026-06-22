package mock_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/victormf2/criss/test/internal/expect"
	"github.com/victormf2/criss/test/internal/mock"
)

func TestMockFunction(t *testing.T) {
	t.Run("Call", func(t *testing.T) {
		t.Run("should return values from default implementation", func(t *testing.T) {
			mockFunction := mock.NewMockFunction("mock", func(a int) int {
				return a + 1
			})

			returnedValues := mockFunction.Call(1)

			if len(returnedValues) != 1 {
				t.Fatalf("expected 1 return value, but got %d", len(returnedValues))
			}

			if returnedValues[0] != 2 {
				t.Fatalf("expected returned value == 2, but got %v", returnedValues[0])
			}
		})

		t.Run("should handle parallel calls", func(t *testing.T) {
			mockFunction := mock.NewMockFunction("mock", func() {})

			wg := sync.WaitGroup{}
			for range 50 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					mockFunction.Call()
				}()
			}
			wg.Wait()

			numberOfCalls := len(mockFunction.Calls())
			if numberOfCalls != 50 {
				t.Fatalf("should have been called exactly 50 times, but was called %d", numberOfCalls)
			}
		})
	})
	t.Run("Calls", func(t *testing.T) {
		t.Run("should return all calls", func(t *testing.T) {
			mockFunction := mock.NewMockFunction("mock", func(a int) int {
				return a + 1
			})

			mockFunction.Call(1)
			mockFunction.Call(2)

			calls := mockFunction.Calls()

			if len(calls) != 2 {
				t.Fatalf("expected 2 calls, but got %d", len(calls))
			}

			call0Args := calls[0].Args()
			call0ReturnedValues := calls[0].ReturnedValues()

			if len(call0Args) != 1 {
				t.Fatalf("expected 1 arg, but got %d", len(call0Args))
			}

			if len(call0ReturnedValues) != 1 {
				t.Fatalf("expected 1 return value, but got %d", len(call0ReturnedValues))
			}

			if call0Args[0] != 1 {
				t.Fatalf("expected arg == 1, but got %v", call0Args[0])
			}

			if call0ReturnedValues[0] != 2 {
				t.Fatalf("expected return value == 2, but got %v", call0ReturnedValues[0])
			}

			call1Args := calls[1].Args()
			call1ReturnedValues := calls[1].ReturnedValues()

			if len(call1Args) != 1 {
				t.Fatalf("expected 1 arg, but got %d", len(call1Args))
			}

			if len(call1ReturnedValues) != 1 {
				t.Fatalf("expected 1 return value, but got %d", len(call1ReturnedValues))
			}

			if call1Args[0] != 2 {
				t.Fatalf("expected arg == 2, but got %v", call1Args[0])
			}

			if call1ReturnedValues[0] != 3 {
				t.Fatalf("expected return value == 3, but got %v", call1ReturnedValues[0])
			}
		})
	})

	t.Run("Default", func(t *testing.T) {
		t.Run("should override default implementation", func(t *testing.T) {
			mockFunction := mock.NewMockFunction("mock", func(a int) int {
				return a + 1
			})

			mockFunction.Default(func(a int) int {
				return a + 2
			})

			returnedValues := mockFunction.Call(1)

			if len(returnedValues) != 1 {
				t.Fatalf("expected 1 return value, but got %d", len(returnedValues))
			}

			if returnedValues[0] != 3 {
				t.Fatalf("expected return value == 3, but got %v", returnedValues[0])
			}
		})
	})

	t.Run("On", func(t *testing.T) {
		t.Run("Do", func(t *testing.T) {
			t.Run("should override implementation for matching args", func(t *testing.T) {
				mockFunction := mock.NewMockFunction("mock", func(a int) int {
					return a + 1
				})
				mockFunction.On(1).Do(func(_ int) int {
					return 5
				})
				mockFunction.On(&customIntMatcher{expected: 2}).Do(func(_ int) int {
					return 10
				})

				returnedValues0 := mockFunction.Call(1)
				if len(returnedValues0) != 1 {
					t.Fatalf("expected 1 returned value, but got %d", len(returnedValues0))
				}
				if returnedValues0[0] != 5 {
					t.Fatalf("expected returned value == 5, but got %v", returnedValues0[0])
				}

				returnedValues1 := mockFunction.Call(2)
				if len(returnedValues1) != 1 {
					t.Fatalf("expected 1 returned value, but got %d", len(returnedValues1))
				}
				if returnedValues1[0] != 10 {
					t.Fatalf("expected returned value == 10, but got %v", returnedValues1[0])
				}
			})
		})

		t.Run("Return", func(t *testing.T) {
			t.Run("should override implementation for matching args", func(t *testing.T) {
				mockFunction := mock.NewMockFunction("mock", func(a int) int {
					return a + 1
				})
				mockFunction.On(1).Return(5)
				mockFunction.On(&customIntMatcher{expected: 2}).Return(10)

				returnedValues0 := mockFunction.Call(1)
				if len(returnedValues0) != 1 {
					t.Fatalf("expected 1 returned value, but got %d", len(returnedValues0))
				}
				if returnedValues0[0] != 5 {
					t.Fatalf("expected returned value == 5, but got %v", returnedValues0[0])
				}

				returnedValues1 := mockFunction.Call(2)
				if len(returnedValues1) != 1 {
					t.Fatalf("expected 1 returned value, but got %d", len(returnedValues1))
				}
				if returnedValues1[0] != 10 {
					t.Fatalf("expected returned value == 10, but got %v", returnedValues1[0])
				}
			})
		})

		t.Run("Once", func(t *testing.T) {
			t.Run("should use setup implementation only once", func(t *testing.T) {
				mockFunction := mock.NewMockFunction("mock", func(a int) int {
					return a + 1
				})
				mockFunction.On(1).Return(5).Once()

				returnedValues0 := mockFunction.Call(1)
				if len(returnedValues0) != 1 {
					t.Fatalf("expected 1 returned value, but got %d", len(returnedValues0))
				}
				if returnedValues0[0] != 5 {
					t.Fatalf("expected returned value == 5, but got %v", returnedValues0[0])
				}

				returnedValues1 := mockFunction.Call(1)
				if len(returnedValues1) != 1 {
					t.Fatalf("expected 1 returned value, but got %d", len(returnedValues1))
				}
				if returnedValues1[0] != 2 {
					t.Fatalf("expected returned value == 2, but got %v", returnedValues1[0])
				}
			})
		})

		t.Run("Times", func(t *testing.T) {
			t.Run("should use setup implementation only the specified number of times", func(t *testing.T) {
				mockFunction := mock.NewMockFunction("mock", func(a int) int {
					return a + 1
				})
				mockFunction.On(1).Return(5).Times(2)

				returnedValues0 := mockFunction.Call(1)
				if len(returnedValues0) != 1 {
					t.Fatalf("expected 1 returned value, but got %d", len(returnedValues0))
				}
				if returnedValues0[0] != 5 {
					t.Fatalf("expected returned value == 5, but got %v", returnedValues0[0])
				}

				returnedValues1 := mockFunction.Call(1)
				if len(returnedValues1) != 1 {
					t.Fatalf("expected 1 returned value, but got %d", len(returnedValues1))
				}
				if returnedValues1[0] != 5 {
					t.Fatalf("expected returned value == 5, but got %v", returnedValues1[0])
				}

				returnedValues2 := mockFunction.Call(1)
				if len(returnedValues2) != 1 {
					t.Fatalf("expected 1 returned value, but got %d", len(returnedValues2))
				}
				if returnedValues2[0] != 2 {
					t.Fatalf("expected returned value == 2, but got %v", returnedValues2[0])
				}
			})
		})
	})

	t.Run("should not call setup function more than specified number of times", func(t *testing.T) {
		mockFunction := mock.NewMockFunction("mock", func(_ string) int32 { return int32(0) })

		mockFunction.On("a").Return(int32(1)).Times(3)

		sum := int32(0)

		wg := sync.WaitGroup{}
		for range 50 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				returnValues := mockFunction.Call("a")
				value := returnValues[0].(int32)

				atomic.AddInt32(&sum, value)
			}()
		}
		wg.Wait()

		if sum != 3 {
			t.Fatalf("expected setup function to be called exactly 3 times, but was %d", sum)
		}

	})
}

type customIntMatcher struct {
	expected int
}

func (c *customIntMatcher) Match(value any) expect.MatchResult {
	switch n := value.(type) {
	case int:
		if n == c.expected {
			return expect.Matches()
		}
		return expect.DoesNotMatch("doesn't match", nil)
	default:
		return expect.DoesNotMatch("doesn't match", nil)
	}
}

var _ expect.Matcher = &customIntMatcher{}
