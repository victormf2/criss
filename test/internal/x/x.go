// So package x was created to make some syntax sugars
//
// This is the final goal:
//
//	x.Map{
//		m.short: x.NewLineIndent(
//			x.Map{
//				"Expected": m.expected,// works this way
//				z.StringerValue("Received"): z.StringerValue(m.actual),// this way also if you are nuts
//			}
//		)
//	}
package x

import (
	"fmt"
	"reflect"

	"github.com/victormf2/criss/test/internal/z"
)

type Map map[any]any

func (m Map) String() string {
	stringerMap := z.StringerMap{}
	for key, value := range m {
		keyStringer := getStringerOrValue(key)
		valueStringer := getStringerOrValue(value)
		stringerMap[keyStringer] = valueStringer
	}

	return stringerMap.String()
}

func Concat(items ...any) fmt.Stringer {
	stringers := z.MapFilter(items, z.WithIndex2(getStringer))
	return z.StringerConcat(stringers...)
}

func NewLineIndent(prefix string, lines any) fmt.Stringer {

	return Concat("\n", z.StringerIndent(prefix, Join("\n", lines)))
}

func Join(separator string, items any) fmt.Stringer {
	singleStringer, isStringer := getStringer(items)
	if isStringer {
		return singleStringer
	}

	itemStringers := []fmt.Stringer{}
	itemsReflect := reflect.ValueOf(items)
	if itemsReflect.Kind() == reflect.Slice || itemsReflect.Kind() == reflect.Array {
		for i := 0; i < itemsReflect.Len(); i++ {
			item := itemsReflect.Index(i).Interface()
			itemStringer, isStringer := getStringer(item)
			if isStringer {
				itemStringers = append(itemStringers, itemStringer)
			}
		}
		return z.StringerJoin(separator, itemStringers)
	}

	return z.StringerEmpty
}

func List(items ...any) fmt.Stringer {
	stringers := z.Map(items, z.WithIndex(getStringerOrValue))
	return z.StringerList[fmt.Stringer](stringers)
}

func getStringer(value any) (fmt.Stringer, bool) {
	valueStringer, isStringer := value.(fmt.Stringer)
	if isStringer {
		return valueStringer, true
	}
	valueString, isString := value.(string)
	if isString {
		return z.StringerValue(valueString), true
	}
	return nil, false
}

func getStringerOrValue(value any) fmt.Stringer {
	stringer, isStringer := getStringer(value)
	if isStringer {
		return stringer
	}

	return z.StringerValue(fmt.Sprintf("%+v", value))
}
