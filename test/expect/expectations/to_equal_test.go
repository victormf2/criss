package expectations_test

import (
	"testing"

	"github.com/victormf2/criss/test/expect/expectations"
	"github.com/victormf2/criss/test/runtime"
)

func TestToEqual(t *testing.T) {
	testCases := []struct {
		desc        string
		actualValue any
		failed      bool
	}{
		{
			desc: "doesn't fail when values are equal",
			actualValue: BigStruct{
				String: "a",
				Number: 2,
			},
			failed: false,
		},
		{
			desc: "fails when values are not equal",
			actualValue: BigStruct{
				String: "a",
				Number: 2,
				Bool:   true,
			},
			failed: true,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {

			expectedValue := BigStruct{
				String: "a",
				Number: 2,
			}

			mockT := &runtime.MockT{}
			expectations.NewExpector(tC.actualValue).ToEqual(mockT, expectedValue)
			if tC.failed != mockT.Failed {
				t.Errorf("Expect it to fail the test: %v, actually failed: %v", tC.failed, mockT.Failed)
			}
		})
	}

}
