package s

import "reflect"

type Struct map[string]ISchema

func (s Struct) Parse(value any, target any) *ParseError {
	targetVal := reflect.ValueOf(target)
	if targetVal.Kind() != reflect.Ptr {
		panic("Struct.Parse: target must be a pointer to a struct")
	}
	targetElem := targetVal.Elem()
	if targetElem.Kind() != reflect.Struct {
		panic("Struct.Parse: target must point to a struct")
	}

	valueVal := reflect.ValueOf(value)
	if valueVal.Kind() == reflect.Ptr {
		valueVal = valueVal.Elem()
	}
	if valueVal.Kind() != reflect.Struct {
		panic("Struct.Parse: value must be a struct or a pointer to a struct")
	}

	targetFields := map[string]reflect.Value{}
	targetFieldTypes := map[string]reflect.StructField{}
	targetType := targetElem.Type()
	for i := 0; i < targetElem.NumField(); i++ {
		f := targetType.Field(i)
		targetFields[f.Name] = targetElem.Field(i)
		targetFieldTypes[f.Name] = f
	}

	var allIssues []ParseIssue

	for fieldName, schema := range s {
		targetField, ok := targetFields[fieldName]
		if !ok {
			panic("Struct.Parse: target struct is missing field \"" + fieldName + "\"")
		}
		_ = targetFieldTypes[fieldName]

		valueField := valueVal.FieldByName(fieldName)
		if !valueField.IsValid() {
			allIssues = append(allIssues, ParseIssue{
				Path:    []string{fieldName},
				Message: "missing field",
				Code:    "missing_field",
			})
			continue
		}

		var fieldValue any
		if valueField.Kind() == reflect.Ptr && valueField.IsNil() {
			fieldValue = nil
		} else {
			fieldValue = valueField.Interface()
		}

		parseErr := schema.Parse(fieldValue, targetField.Addr().Interface())
		if parseErr != nil {
			for _, issue := range parseErr.Issues {
				issue.Path = append([]string{fieldName}, issue.Path...)
				allIssues = append(allIssues, issue)
			}
		}
	}

	if len(allIssues) > 0 {
		return &ParseError{
			Message: "validation failed",
			Issues:  allIssues,
		}
	}
	return nil
}
