package s

import "reflect"

type OptionalSchema struct {
	inner ISchema
}

func Optional(inner ISchema) OptionalSchema {
	return OptionalSchema{inner: inner}
}

func (s OptionalSchema) Parse(value any, target any) *ParseError {
	targetVal := reflect.ValueOf(target)
	if targetVal.Kind() != reflect.Ptr {
		panic("OptionalSchema.Parse: target must be a pointer")
	}

	targetElem := targetVal.Elem()
	if targetElem.Kind() != reflect.Ptr {
		panic("OptionalSchema.Parse: target element must be a pointer")
	}

	if value == nil {
		targetElem.Set(reflect.Zero(targetElem.Type()))
		return nil
	}

	val := reflect.ValueOf(value)
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			targetElem.Set(reflect.Zero(targetElem.Type()))
			return nil
		}
		value = val.Elem().Interface()
	}

	innerType := targetElem.Type().Elem()
	innerTarget := reflect.New(innerType)

	parseErr := s.inner.Parse(value, innerTarget.Interface())
	if parseErr != nil {
		return parseErr
	}

	targetElem.Set(innerTarget)
	return nil
}
