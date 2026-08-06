package matchers

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/victormf2/criss/test/internal/x"
	"github.com/victormf2/criss/test/internal/z"
)

type MapMatcher interface {
	Matcher
	WithLength(length int) MapMatcher
	WithMaxLength(max int) MapMatcher
	WithMinLength(min int) MapMatcher
	WithLengthBetween(min int, max int) MapMatcher
	ContainingAny(keyValues ...[2]any) MapMatcher
	ContainingAll(keyValues ...[2]any) MapMatcher
	ContainingAnyKeys(keys ...any) MapMatcher
	ContainingAllKeys(keys ...any) MapMatcher
	ContainingAnyValues(values ...any) MapMatcher
	ContainingAllValues(values ...any) MapMatcher
}

func NewMapMatcher() MapMatcher {
	return &mapMatcher{}
}

type mapMatcher struct {
	rules []mapMatchingRule
}

type mapMatchingRule interface {
	fmt.Stringer
	// A reflect.Value is provided because it's currently
	// impossible to encode via types any map of any key to any value.
	//
	// actualMapReflect always refere to a reflect.Value with
	Match(actualMapReflect reflect.Value) MatchResult
}

func (a mapMatcher) String() string {
	if len(a.rules) == 0 {
		return "map"
	}

	if len(a.rules) == 1 {
		mapDeepEqual, ok := a.rules[0].(mapDeepEqual)
		if ok {
			return mapDeepEqual.String()
		}
		mapNil, ok := a.rules[0].(mapNil)
		if ok {
			return mapNil.String()
		}
	}
	return x.Map{
		"map": x.NewLineIndent(
			"\t", z.StringerList[mapMatchingRule](a.rules),
		),
	}.String()
}

func (a mapMatcher) withRule(rule mapMatchingRule) mapMatcher {
	a.rules = append(slices.Clone(a.rules), rule)
	return a
}

// --------
type mapWithLength struct {
	expectedLength int
}

func (s mapWithLength) String() string {
	return fmt.Sprintf("length = %v", s.expectedLength)
}

func (w mapWithLength) Match(actualMapReflect reflect.Value) MatchResult {
	actualLength := actualMapReflect.Len()
	if actualLength == w.expectedLength {
		return Result.Matching()
	}
	return Result.NotMatching(
		Result.Message(
			"invalid length",
			w.String(),
			fmt.Sprint(actualMapReflect.Len()),
		),
		nil,
	)
}

func (a mapMatcher) WithLength(length int) MapMatcher {
	return a.withRule(mapWithLength{
		expectedLength: length,
	})
}

// --------
type mapWithMaxLength struct {
	expectedMaxLength int
}

func (s mapWithMaxLength) String() string {
	return fmt.Sprintf("length <= %v", s.expectedMaxLength)
}

func (w mapWithMaxLength) Match(actualMapReflect reflect.Value) MatchResult {
	actualLength := actualMapReflect.Len()
	if actualLength <= w.expectedMaxLength {
		return Result.Matching()
	}
	return Result.NotMatching(
		Result.Message(
			"invalid length",
			w.String(),
			fmt.Sprint(actualMapReflect.Len()),
		),
		nil,
	)
}

func (a mapMatcher) WithMaxLength(maxLength int) MapMatcher {
	return a.withRule(mapWithMaxLength{
		expectedMaxLength: maxLength,
	})
}

// --------
type mapWithMinLength struct {
	expectedMinLength int
}

func (s mapWithMinLength) String() string {
	return fmt.Sprintf("length >= %v", s.expectedMinLength)
}

func (w mapWithMinLength) Match(actualMapReflect reflect.Value) MatchResult {
	actualLength := actualMapReflect.Len()
	if actualLength >= w.expectedMinLength {
		return Result.Matching()
	}
	return Result.NotMatching(
		Result.Message(
			"invalid length",
			w.String(),
			fmt.Sprint(actualMapReflect.Len()),
		),
		nil,
	)
}

func (a mapMatcher) WithMinLength(minLength int) MapMatcher {
	return a.withRule(mapWithMinLength{
		expectedMinLength: minLength,
	})
}

// --------
type mapWithLengthBetween struct {
	expectedMinLength int
	expectedMaxLength int
}

func (s mapWithLengthBetween) String() string {
	return fmt.Sprintf("%v <= length <= %v", s.expectedMinLength, s.expectedMaxLength)
}

func (w mapWithLengthBetween) Match(actualMapReflect reflect.Value) MatchResult {
	actualLength := actualMapReflect.Len()
	if w.expectedMinLength <= actualLength && actualLength <= w.expectedMaxLength {
		return Result.Matching()
	}
	return Result.NotMatching(
		Result.Message(
			"invalid length",
			w.String(),
			fmt.Sprint(actualMapReflect.Len()),
		),
		nil,
	)
}

func (a mapMatcher) WithLengthBetween(minLength int, maxLength int) MapMatcher {
	return a.withRule(mapWithLengthBetween{
		expectedMinLength: minLength,
		expectedMaxLength: maxLength,
	})
}

// --------
type mapContainingAny struct {
	expectedKeyValueMatchers []keyValueMatcher
}

func (s mapContainingAny) String() string {
	list := z.StringerList[keyValueMatcher](s.expectedKeyValueMatchers)
	return x.Concat("containing any:", x.NewLineIndent("\t", list)).String()
}

func (c mapContainingAny) Match(actualMapReflect reflect.Value) MatchResult {
	for _, matcher := range c.expectedKeyValueMatchers {
		matchResult, _ := matchAnyItemInMap(matcher, actualMapReflect)
		if matchResult.Matches() {
			return Result.Matching()
		}
	}

	actualValues := x.Map{}
	mapIter := actualMapReflect.MapRange()
	for mapIter.Next() {
		key := mapIter.Key().Interface()
		value := mapIter.Key().Interface()
		actualValues[key] = value
	}

	return Result.NotMatching(
		Result.Message(
			"invalid map",
			c.String(),
			actualValues.String(),
		),
		nil,
	)
}

func (a mapMatcher) ContainingAny(keyValues ...[2]any) MapMatcher {
	return a.withRule(mapContainingAny{
		expectedKeyValueMatchers: getKeyValueMatchers(keyValues),
	})
}

// --------
type mapContainingAll struct {
	expectedKeyValueMatchers []keyValueMatcher
}

func (s mapContainingAll) String() string {
	list := z.StringerList[keyValueMatcher](s.expectedKeyValueMatchers)
	return x.Concat("containing all:", x.NewLineIndent("\t", list)).String()
}

func (c mapContainingAll) Match(actualMapReflect reflect.Value) MatchResult {
	unmatchedMatchers := []keyValueMatcher{}
	matchedKeys := map[any]bool{}
	matchedMatchers := []keyValueMatcher{}
	for _, matcher := range c.expectedKeyValueMatchers {
		matchResult, matchKey := matchAnyItemInMap(matcher, actualMapReflect)
		if matchResult.Matches() {
			matchedMatchers = append(matchedMatchers, matcher)
			matchedKeys[matchKey] = true
		} else {
			unmatchedMatchers = append(unmatchedMatchers, matcher)
		}
	}

	if len(unmatchedMatchers) == 0 {
		return Result.Matching()
	}

	unmatchedKeyValues := []any{}
	mapIter := actualMapReflect.MapRange()
	for mapIter.Next() {
		key := mapIter.Key().Interface()
		value := mapIter.Value().Interface()
		if !matchedKeys[key] {
			unmatchedKeyValues = append(unmatchedKeyValues, x.Map{key: value})
		}
	}

	return Result.NotMatching(
		Result.Message(
			"invalid map",
			c.String(),
			x.Map{
				fmt.Sprintf("%d expected items not found", len(unmatchedMatchers)): x.NewLineIndent(
					"\t", z.StringerList[keyValueMatcher](unmatchedMatchers),
				),
				fmt.Sprintf("%d actual items not matched", len(unmatchedKeyValues)): x.NewLineIndent(
					"\t", x.List(unmatchedKeyValues...),
				),
			}.String(),
		),
		nil,
	)
}

func (a mapMatcher) ContainingAll(keyValues ...[2]any) MapMatcher {
	return a.withRule(mapContainingAll{
		expectedKeyValueMatchers: getKeyValueMatchers(keyValues),
	})
}

// --------
type mapContainingAnyKeys struct {
	expectedKeyMatchers []Matcher
}

func (s mapContainingAnyKeys) String() string {
	list := z.StringerList[Matcher](s.expectedKeyMatchers)
	return x.Concat("containing any key:", x.NewLineIndent("\t", list)).String()
}

func (c mapContainingAnyKeys) Match(actualMapReflect reflect.Value) MatchResult {
	for _, matcher := range c.expectedKeyMatchers {
		matchResult, _ := matchAnyKeyInMap(matcher, actualMapReflect)
		if matchResult.Matches() {
			return Result.Matching()
		}
	}

	actualKeys := []any{}
	mapIter := actualMapReflect.MapRange()
	for mapIter.Next() {
		key := mapIter.Key().Interface()
		actualKeys = append(actualKeys, key)
	}

	return Result.NotMatching(
		Result.Message(
			"invalid keys",
			c.String(),
			x.List(actualKeys...).String(),
		),
		nil,
	)
}

func (a mapMatcher) ContainingAnyKeys(keys ...any) MapMatcher {
	return a.withRule(mapContainingAnyKeys{
		expectedKeyMatchers: getKeyMatchers(keys),
	})
}

// --------
type mapContainingAllKeys struct {
	expectedKeyMatchers []Matcher
}

func (s mapContainingAllKeys) String() string {
	list := z.StringerList[Matcher](s.expectedKeyMatchers)
	return x.Concat("containing all keys:", x.NewLineIndent("\t", list)).String()
}

func (c mapContainingAllKeys) Match(actualMapReflect reflect.Value) MatchResult {
	unmatchedMatchers := []Matcher{}
	matchedKeys := map[any]bool{}
	matchedMatchers := []Matcher{}
	for _, matcher := range c.expectedKeyMatchers {
		matchResult, matchKey := matchAnyKeyInMap(matcher, actualMapReflect)
		if matchResult.Matches() {
			matchedMatchers = append(matchedMatchers, matcher)
			matchedKeys[matchKey] = true
		} else {
			unmatchedMatchers = append(unmatchedMatchers, matcher)
		}
	}

	if len(unmatchedMatchers) == 0 {
		return Result.Matching()
	}

	unmatchedKeys := []any{}
	mapIter := actualMapReflect.MapRange()
	for mapIter.Next() {
		key := mapIter.Key().Interface()
		if !matchedKeys[key] {
			unmatchedKeys = append(unmatchedKeys, key)
		}
	}

	return Result.NotMatching(
		Result.Message(
			"invalid map",
			c.String(),
			x.Map{
				fmt.Sprintf("%d expected keys not found", len(unmatchedMatchers)): x.NewLineIndent(
					"\t", z.StringerList[Matcher](unmatchedMatchers),
				),
				fmt.Sprintf("%d actual keys not matched", len(unmatchedKeys)): x.NewLineIndent(
					"\t", x.List(unmatchedKeys...),
				),
			}.String(),
		),
		nil,
	)
}

func (a mapMatcher) ContainingAllKeys(keys ...any) MapMatcher {
	return a.withRule(mapContainingAllKeys{
		expectedKeyMatchers: getKeyMatchers(keys),
	})
}

// --------
type mapContainingAnyValues struct {
	expectedValueMatchers []Matcher
}

func (s mapContainingAnyValues) String() string {
	list := z.StringerList[Matcher](s.expectedValueMatchers)
	return x.Concat("containing any value:", x.NewLineIndent("\t", list)).String()
}

func (c mapContainingAnyValues) Match(actualMapReflect reflect.Value) MatchResult {
	for _, matcher := range c.expectedValueMatchers {
		matchResult, _ := matchAnyValueInMap(matcher, actualMapReflect)
		if matchResult.Matches() {
			return Result.Matching()
		}
	}

	actualValues := []any{}
	mapIter := actualMapReflect.MapRange()
	for mapIter.Next() {
		value := mapIter.Value().Interface()
		actualValues = append(actualValues, value)
	}

	return Result.NotMatching(
		Result.Message(
			"invalid values",
			c.String(),
			x.List(actualValues...).String(),
		),
		nil,
	)
}

func (a mapMatcher) ContainingAnyValues(values ...any) MapMatcher {
	return a.withRule(mapContainingAnyValues{
		expectedValueMatchers: getKeyMatchers(values),
	})
}

// --------
type mapContainingAllValues struct {
	expectedValueMatchers []Matcher
}

func (s mapContainingAllValues) String() string {
	list := z.StringerList[Matcher](s.expectedValueMatchers)
	return x.Concat("containing all values:", x.NewLineIndent("\t", list)).String()
}

func (c mapContainingAllValues) Match(actualMapReflect reflect.Value) MatchResult {
	unmatchedMatchers := []Matcher{}
	matchedKeys := map[any]bool{}
	matchedMatchers := []Matcher{}
	for _, matcher := range c.expectedValueMatchers {
		matchResult, matchKey := matchAnyValueInMap(matcher, actualMapReflect)
		if matchResult.Matches() {
			matchedMatchers = append(matchedMatchers, matcher)
			matchedKeys[matchKey] = true
		} else {
			unmatchedMatchers = append(unmatchedMatchers, matcher)
		}
	}

	if len(unmatchedMatchers) == 0 {
		return Result.Matching()
	}

	unmatchedValues := []any{}
	mapIter := actualMapReflect.MapRange()
	for mapIter.Next() {
		key := mapIter.Key().Interface()
		value := mapIter.Value().Interface()
		if !matchedKeys[key] {
			unmatchedValues = append(unmatchedValues, value)
		}
	}

	return Result.NotMatching(
		Result.Message(
			"invalid map",
			c.String(),
			x.Map{
				fmt.Sprintf("%d expected values not found", len(unmatchedMatchers)): x.NewLineIndent(
					"\t", z.StringerList[Matcher](unmatchedMatchers),
				),
				fmt.Sprintf("%d actual values not matched", len(unmatchedValues)): x.NewLineIndent(
					"\t", x.List(unmatchedValues...),
				),
			}.String(),
		),
		nil,
	)
}

func (a mapMatcher) ContainingAllValues(values ...any) MapMatcher {
	return a.withRule(mapContainingAllValues{
		expectedValueMatchers: getKeyMatchers(values),
	})
}

// ------

type mapDeepEqual struct {
	expectedMapMatcher map[Matcher]Matcher
}

func (s mapDeepEqual) String() string {
	stringerMap := z.StringerMap{}
	for key, value := range s.expectedMapMatcher {
		stringerMap[key] = value
	}
	return x.Concat("{", x.NewLineIndent(
		"\t", stringerMap,
	), "}").String()
}

func (s mapDeepEqual) Match(actualMapReflect reflect.Value) MatchResult {
	if len(s.expectedMapMatcher) != actualMapReflect.Len() {
		return Result.NotMatching(
			Result.Message(
				"not equal",
				fmt.Sprintf("map with length %d", len(s.expectedMapMatcher)),
				fmt.Sprintf("length %d", actualMapReflect.Len()),
			),
			nil,
		)
	}

	actualMapAny := map[any]any{}
	mapIter := actualMapReflect.MapRange()
	for mapIter.Next() {
		key := mapIter.Key().Interface()
		value := mapIter.Key().Interface()
		actualMapAny[key] = value
	}

	actualMapAnyReflect := reflect.ValueOf(actualMapAny)

	problemsByField := map[any]MatchResult{}
	for keyMatcher, valueMatcher := range s.expectedMapMatcher {
		keyMatchResult, actualKey := matchAnyKeyInMap(keyMatcher, actualMapAnyReflect)
		if !keyMatchResult.Matches() {
			problemsByField[keyMatcher] = keyMatchResult
			continue
		}
		actualValue := actualMapAny[actualKey]
		valueMatchResult := valueMatcher.Match(actualValue)
		if !valueMatchResult.Matches() {
			problemsByField[actualKey] = valueMatchResult
			continue
		}

		delete(actualMapAny, actualKey)
	}

	if len(problemsByField) == 0 {
		return Result.Matching()
	}

	return Result.NotMatching(z.StringerValue("maps not equal"), problemsByField)
}

func (a mapMatcher) DeepEqual(value any) MapMatcher {
	mapReflect, isMap := getMap(value)
	if !isMap {
		panic("only DeepEqual to maps or nil accepted here")
	}
	if mapReflect.IsNil() || mapReflect.Len() == 0 {
		a.rules = []mapMatchingRule{mapNil{}}
		return a
	}
	expectedMapMatcher := map[Matcher]Matcher{}
	mapIter := mapReflect.MapRange()
	for mapIter.Next() {
		key := mapIter.Key().Interface()
		value := mapIter.Value().Interface()

		keyMatcher := getMapKeyMatcher(key)
		valueMatcher := getMapValueMatcher(value)
		expectedMapMatcher[keyMatcher] = valueMatcher
	}
	a.rules = []mapMatchingRule{mapDeepEqual{
		expectedMapMatcher: expectedMapMatcher,
	}}
	return a
}

// --------

type mapNil struct {
	expectedValueMatchers []Matcher
}

func (s mapNil) String() string {
	return "nil"
}

func (s mapNil) Match(actualMapReflect reflect.Value) MatchResult {
	if actualMapReflect.IsNil() || actualMapReflect.Len() == 0 {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not equal",
			s.String(),
			fmt.Sprint(actualMapReflect.Interface()),
		),
		nil,
	)
}

// ------
func (a mapMatcher) Match(actualValue any) MatchResult {
	actualMapReflect, isMap := getMap(actualValue)
	if !isMap {
		return Result.NotMatching(
			Result.Message(
				"invalid type",
				"map",
				fmt.Sprintf("%T", actualValue),
			),
			nil,
		)
	}

	if actualMapReflect.IsNil() {
		actualMapReflect = reflect.ValueOf([]any{})
	}

	failedMatchResults := []MatchResult{}
	for _, rule := range a.rules {
		matchResult := rule.Match(actualMapReflect)
		if !matchResult.Matches() {
			failedMatchResults = append(failedMatchResults, matchResult)
		}
	}

	if len(failedMatchResults) == 0 {
		return Result.Matching()
	}

	if len(failedMatchResults) == 1 {
		return failedMatchResults[0]
	}

	return Result.NotMatching(
		Result.Message(
			"invalid map",
			a.String(),
			x.NewLineIndent(
				"\t", z.StringerList[MatchResult](failedMatchResults),
			).String(),
		),
		nil,
	)
}

type keyValueMatcher struct {
	keyMatcher   Matcher
	valueMatcher Matcher
}

func (m keyValueMatcher) String() string {
	return x.Map{m.keyMatcher: m.valueMatcher}.String()
}

func (m keyValueMatcher) Match(actualKey any, actualValue any) fmt.Stringer {
	keyResult := m.keyMatcher.Match(actualKey)
	if !keyResult.Matches() {
		return x.Map{"invalid key": keyResult}
	}
	valueResult := m.valueMatcher.Match(actualValue)
	if !valueResult.Matches() {
		return x.Map{"invalid value": valueResult}
	}
	return nil
}

func getKeyValueMatchers(expectedKeyValuePairs [][2]any) []keyValueMatcher {
	return z.Map(expectedKeyValuePairs, func(_ int, kv [2]any) keyValueMatcher {
		expectedKey := kv[0]
		expectedValue := kv[1]

		keyMatcher := getMapKeyMatcher(expectedKey)
		valueMatcher := getMapValueMatcher(expectedValue)

		keyValueMatcher := keyValueMatcher{
			keyMatcher:   keyMatcher,
			valueMatcher: valueMatcher,
		}
		return keyValueMatcher
	})
}

func getKeyMatchers(expectedKeys []any) []Matcher {
	return z.Map(expectedKeys, z.WithIndex(getMapKeyMatcher))
}

func getValueMatchers(expectedKeys []any) []Matcher {
	return z.Map(expectedKeys, z.WithIndex(getMapValueMatcher))
}

func getMapKeyMatcher(expectedKey any) Matcher {
	switch v := expectedKey.(type) {
	case Matcher:
		return v
	default:
		return NewDeepEqualMatcher(expectedKey)
	}
}

func getMapValueMatcher(expectedValue any) Matcher {
	switch v := expectedValue.(type) {
	case Matcher:
		return v
	default:
		return NewDeepEqualMatcher(expectedValue)
	}
}

func matchAnyItemInMap(matcher keyValueMatcher, mapReflect reflect.Value) (MatchResult, any) {
	mapIter := mapReflect.MapRange()
	for mapIter.Next() {
		keyReflect := mapIter.Key()
		valueReflect := mapIter.Value()

		result := matcher.Match(keyReflect.Interface(), valueReflect.Interface())
		if result == nil {
			return Result.Matching(), keyReflect.Interface()
		}
	}

	return Result.NotMatching(
		Result.Message(
			"no matching key-value",
			matcher.String(),
			"map with no matching key-values",
		),
		nil,
	), nil
}

func matchAnyKeyInMap(keyMatcher Matcher, mapReflect reflect.Value) (MatchResult, any) {
	mapIter := mapReflect.MapRange()
	for mapIter.Next() {
		key := mapIter.Key().Interface()

		result := keyMatcher.Match(key)
		if result == nil {
			return Result.Matching(), key
		}
	}

	return Result.NotMatching(
		Result.Message(
			"no matching key",
			keyMatcher.String(),
			"map with no matching keys",
		),
		nil,
	), nil
}

func matchAnyValueInMap(valueMatcher Matcher, mapReflect reflect.Value) (MatchResult, any) {
	mapIter := mapReflect.MapRange()
	for mapIter.Next() {
		key := mapIter.Key().Interface()
		value := mapIter.Value().Interface()

		result := valueMatcher.Match(value)
		if result == nil {
			return Result.Matching(), key
		}
	}

	return Result.NotMatching(
		Result.Message(
			"no matching value",
			valueMatcher.String(),
			"map with no matching values",
		),
		nil,
	), nil
}

func getMap(value any) (reflect.Value, bool) {
	var zeroValue reflect.Value
	mapReflect := reflect.ValueOf(value)
	if mapReflect.IsNil() ||
		mapReflect.Kind() == reflect.Map {
		return mapReflect, true
	}
	return zeroValue, false
}
