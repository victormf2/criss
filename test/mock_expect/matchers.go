package mock_expect

import (
	"fmt"

	"github.com/victormf2/criss/test/internal/x"
	"github.com/victormf2/criss/test/internal/z"
	"github.com/victormf2/criss/test/matchers"
	"github.com/victormf2/criss/test/mock"
)

func Call() CallMatcher {
	return NewCallMatcher()
}

type CallMatcher interface {
	Matcher
	WithArgs(args ...any) CallMatcher
	AtLeast(times int) CallMatcher
	AtMost(times int) CallMatcher
	Times(times int) CallMatcher
	Never() CallMatcher
}

func NewCallMatcher() CallMatcher {
	return callMatcher{}.Times(1)
}

type callMatcher struct {
	timesRule timesMatchingRule
	argsRule  callMatchingRule
}

type callMatchingRule interface {
	fmt.Stringer
	Match(call mock.Call) MatchResult
}

type timesMatchingRule interface {
	fmt.Stringer
	Match(numberOfCalls int) MatchResult
}

func (a callMatcher) String() string {
	if a.argsRule == nil {
		return fmt.Sprintf("called %v", a.timesRule)
	}
	return fmt.Sprintf("called %v %v", a.timesRule, a.argsRule)
}

// -----
type callWithArgs struct {
	expectedArgMatchers []Matcher
}

func (c callWithArgs) String() string {
	return x.Concat(
		"with args(",
		x.NewLineIndent(
			"\t", x.Join(",\n", c.expectedArgMatchers),
		),
		")",
	).String()
}

func (c callWithArgs) Match(actualCall mock.Call) MatchResult {
	actualArgs := actualCall.Args()
	if len(actualArgs) != len(c.expectedArgMatchers) {
		return Result.NotMatching(
			Result.Message(
				"invalid args",
				fmt.Sprintf("%d args", len(c.expectedArgMatchers)),
				fmt.Sprintf("%d args", len(actualArgs)),
			),
			nil,
		)
	}

	problemsByField := map[any]MatchResult{}
	for i, actualArg := range actualArgs {
		matcher := c.expectedArgMatchers[i]
		matchResult := matcher.Match(actualArg)
		if !matchResult.Matches() {
			problemsByField[i] = matchResult
		}
	}

	if len(problemsByField) == 0 {
		return Result.Matching()
	}

	return Result.NotMatching(
		z.StringerValue("args don't match"),
		problemsByField,
	)
}

func (a callMatcher) WithArgs(args ...any) CallMatcher {
	expectedArgs := []Matcher{}
	for _, arg := range args {
		argMatcher := getArgMatcher(arg)
		expectedArgs = append(expectedArgs, argMatcher)
	}
	a.argsRule = callWithArgs{
		expectedArgMatchers: expectedArgs,
	}
	return a
}

// ------

type timesAtLeast struct {
	expectedMinTimes int
}

func (t timesAtLeast) String() string {
	return fmt.Sprintf("at least %d times", t.expectedMinTimes)
}

func (t timesAtLeast) Match(actualTimes int) MatchResult {
	if actualTimes >= t.expectedMinTimes {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"wrong number of calls",
			t.String(),
			fmt.Sprint(actualTimes),
		),
		nil,
	)
}

func (a callMatcher) AtLeast(times int) CallMatcher {
	a.timesRule = timesAtLeast{
		expectedMinTimes: times,
	}
	return a
}

// ------

type timesAtMost struct {
	expectedMaxTimes int
}

func (t timesAtMost) String() string {
	return fmt.Sprintf("at most %d times", t.expectedMaxTimes)
}

func (t timesAtMost) Match(actualTimes int) MatchResult {
	if actualTimes <= t.expectedMaxTimes {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"wrong number of calls",
			t.String(),
			fmt.Sprint(actualTimes),
		),
		nil,
	)
}

func (a callMatcher) AtMost(times int) CallMatcher {
	a.timesRule = timesAtMost{
		expectedMaxTimes: times,
	}
	return a
}

// ------

type timesExact struct {
	expectedTimes int
}

func (t timesExact) String() string {
	return fmt.Sprintf("%d times", t.expectedTimes)
}

func (t timesExact) Match(actualTimes int) MatchResult {
	if actualTimes == t.expectedTimes {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"wrong number of calls",
			t.String(),
			fmt.Sprint(actualTimes),
		),
		nil,
	)
}

func (a callMatcher) Times(times int) CallMatcher {
	a.timesRule = timesExact{
		expectedTimes: times,
	}
	return a
}

// ------

type timesNever struct{}

func (t timesNever) String() string {
	return "never"
}

func (t timesNever) Match(actualTimes int) MatchResult {
	if actualTimes == 0 {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"wrong number of calls",
			t.String(),
			fmt.Sprint(actualTimes),
		),
		nil,
	)
}

func (a callMatcher) Never() CallMatcher {
	a.timesRule = timesNever{}
	return a
}

// ------

func (a callMatcher) Match(actualValue any) MatchResult {
	actualMockFunction, isMockFunction := actualValue.(mock.MockFunction)
	if !isMockFunction {
		return Result.NotMatching(
			Result.Message(
				"invalid type",
				"mock.MockFunction",
				fmt.Sprintf("%T(%v)", actualValue, actualValue),
			),
			nil,
		)
	}

	if a.argsRule == nil {
		numberOfCalls := len(actualMockFunction.Calls())
		matchResult := a.timesRule.Match(numberOfCalls)
		return matchResult
	}

	type callMatchResult struct {
		callIndex   int
		call        mock.Call
		matchResult MatchResult
	}
	matchedCalls := []callMatchResult{}
	unmatchedCalls := []callMatchResult{}
	for callIndex, call := range actualMockFunction.Calls() {
		argsMatchResult := a.argsRule.Match(call)
		callMatchResult := callMatchResult{
			call:        call,
			callIndex:   callIndex,
			matchResult: argsMatchResult,
		}
		if argsMatchResult.Matches() {
			matchedCalls = append(matchedCalls, callMatchResult)
		} else {
			unmatchedCalls = append(unmatchedCalls, callMatchResult)
		}
	}

	numberOfCalls := len(matchedCalls)
	timesMatchResult := a.timesRule.Match(numberOfCalls)
	if timesMatchResult.Matches() {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"wrong calls",
			a.String(),
			x.Map{
				"Unmatched calls": x.NewLineIndent(
					"\t", z.StringerList[fmt.Stringer](
						z.Map(unmatchedCalls, func(_ int, callMatchResult callMatchResult) fmt.Stringer {
							return x.Map{
								fmt.Sprintf("call %d", callMatchResult.callIndex): x.NewLineIndent(
									"\t", callMatchResult.call,
								),
								"result": x.NewLineIndent(
									"\t", callMatchResult.matchResult,
								),
							}
						}),
					),
				),
				"Matched calls": x.NewLineIndent(
					"\t", z.StringerList[fmt.Stringer](
						z.Map(unmatchedCalls, func(_ int, callMatchResult callMatchResult) fmt.Stringer {
							return x.Map{
								fmt.Sprintf("call %d", callMatchResult.callIndex): x.NewLineIndent(
									"\t", callMatchResult.call,
								),
							}
						}),
					),
				),
			}.String(),
		),
		nil,
	)
}

func getArgMatcher(arg any) Matcher {
	switch v := arg.(type) {
	case Matcher:
		return v
	default:
		return matchers.NewDeepEqualMatcher(v)
	}
}

type Matcher = matchers.Matcher
type MatchResult = matchers.MatchResult

var Result = matchers.Result
