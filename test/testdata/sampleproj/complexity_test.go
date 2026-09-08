// complexity_test.go contains table-driven tests containing various combinations of features that indicate undesired complexity.
package sampleproj

import (
	"strings"
	"testing"
)

// TestTableBasedConditionals has multiple table-based conditionals and relevant edge cases inside its runner loop.
func TestTableBasedConditionals(t *testing.T) {
	testVar := 20
	const testConst = 21
	localFunc := func(_ int) bool { return false }
	localStruct := struct{ act func(_ int) bool }{act: localFunc}

	type testScenario struct {
		name       string
		input      int
		want       int
		shouldErr  bool
		errorMsg   string
		check      func() bool
		anyData    any
		mapData    map[string]int
		structData struct{ x int }
	}
	tests := []testScenario{
		{name: "case1", check: func() bool { return false }},
		{name: "case2", check: func() bool { return true }},
	}
	for i, tc := range tests {

		// ======= isolated table-based conditionals =======

		if tc.shouldErr { // field direct usage
		}
		if !tc.shouldErr { // field direct usage (with negation)
		}
		if tc.check != nil { // field comparison against built-in
		}
		if tc.errorMsg != "" { // field comparison against literal
		}
		if tc.input == packageConst { // field comparison against package constant
		}
		if tc.input != testConst { // field comparison against local constant
		}
		if tc.check() { // field function call
		}
		if len(tc.name) == 0 { // built-in function with field argument
		}
		if tc.structData.x > 0 { // field struct member access
		}
		if (&tc.input) != &(*(&tc.want)) { // field usage with pointer operations or parentheses
		}
		if i%2 == 0 { // loop index variable usage
		}
		if tests[i].input > 0 { // index-based scenario field access
		}

		if _, ok := tc.anyData.(string); ok { // field type assertion
		}
		if val, ok := tc.mapData["key"]; ok && val > 0 { // field map access
		}
		if testVar == 10 && tc.shouldErr { // AND with table-based part
		}
		if testVar == 10 || tc.shouldErr { // OR with table-based part
		}
		// field usage in own initializer, with at least one table-based part
		if input, other := tc.input+1, 0; input < other {
		}
		// regular variable in own initializer, AND with at least one table-based part
		if cond := testVar > 0; cond && tc.shouldErr {
		}
		// AND/OR with table-based parts, and at least one table-based part
		if testVar == 20 && ((testConst == 20 && localFunc(tc.want)) || tc.input == 10) {
		}
		// variables in own initializer, plus AND/OR with at least one table-based part
		if one, val := 1, tc.input; one > 0 && (testVar == 20 || (tc.shouldErr && val < 0)) {
		}

		// ======= non-table-based conditionals =======

		if testVar == 10 { // regular variable usage alone
		}
		if testConst == 10 { // constant usage alone
		}
		if tc.input > testVar { // field comparison against regular variable
		}
		if localFunc(tc.input) { // user-defined function with field argument
		}
		if localStruct.act(tc.input) { // function field call from non-scenario struct
		}
		if strings.Contains(tc.name, "x") { // library function
		}
		// regular variable only in own initializer
		if bad := testVar * 2; bad > tc.input {
		}
		// AND/OR with only non-table-based parts
		if testVar == 20 && ((testConst == 20 && localFunc(tc.want)) || tc.input == testVar) {
		}

		// use of variables from disallowed sources
		for _, loopVar := range []bool{true, false} {
			if outerIfVar := !loopVar || true; outerIfVar {
				if outerIfVar || loopVar && tc.input > testVar || tc.input > packageVar {
				}
			}
		}

		// ======= table-based clause propagation & nesting =======

		if testVar == 40 { // not table-based
		} else { // not table-based
		}

		if tc.input == 0 { // table-based
		} else { // table-based because in a chain below a table-based clause
		}

		if testVar == 30 { // not table-based
		} else if packageConst == 10 { // not table-based
		} else if tc.shouldErr { // table-based
		} else if testConst < 0 { // not table-based on its own, but table-based because in a chain below a table-based clause
		} else { // not table-based on its own, but table-based because in a chain below a table-based clause
		}

		if testVar == 30 { // not table-based
			if tc.check != nil { // table-based
				if testConst < 0 { // not table-based, but counted toward the length of its table-based parent
					if tc.input > 0 { // table-based
					}
				}
			}
			if testConst < 0 { // not table-based
			}
		}

		// declared variables can be used in later clauses
		if val := tc.input; false { // not table-based because condition has no table-based parts
		} else if added := val + 1; false { // not table-based because condition has no table-based parts
		} else if val := -1; val > 0 { // not table-based because table-based variable is shadowed by one that is not table-based
		} else if added > 0 { // table-based using initializer variable from an earlier clause
		}

		// variables that are reassigned inside a clause's initializer are treated the same as newly-defined ones
		var existingIfVar int
		if existingIfVar = testVar; existingIfVar > 0 { // not table-based because var is reassigned to something that is NOT table-based
		} else if existingIfVar = tc.input; existingIfVar > 0 { // table-based because var is reassigned to something that IS table-based
		}

		// ======= switch statements =======

		// simple table-based switch expression
		switch tc.input {
		case testVar: // not table-based (`tc.input == testVar`)
		case testConst: // table-based (`tc.input == testConst`)
		default: // table-based because in a chain below a table-based case
		}

		// more complex table-based switch expression
		switch len(tc.name) + 1 {
		case testVar: // not table-based (`len(tc.name) + 1 == testVar`)
		case 10: // table-based (`len(tc.name) + 1 == 10`)
		}

		// table-based switch expression involving initializer
		switch val := tc.input; val {
		case packageVar: // not table-based (`tc.input == packageVar`)
		case 20: // table-based (`tc.input == 20`)
		default: // table-based because in a chain below a table-based case
		}

		// table-based switch expression involving regular variable in initializer
		switch input, other := tc.input, packageVar; input {
		case other: // not table-based (`input == other`)
		case strings.Count("strawberry", "r"): // not table-based (`input == strings.Count(...)`)
		case testConst: // table-based (`input == testConst`)
		}

		// cases with multiple expressions are evaluated like OR operations
		switch tc.input {
		case testVar, packageVar: // not table-based (`tc.input == testVar || tc.input == packageVar`)
		case testConst, packageVar: // table-based (`tc.input == testConst || tc.input == packageVar`)
		}

		// missing switch expression is equivalent to `true`, so each case is evaluated like an if clause
		switch {
		case testVar == 10 || testConst < 200: // not table-based
		case tc.mapData["asdf"] == 9: // table-based
		case testConst == 5: // not table-based on its own, but table-based because in a chain below a table-based case
		}

		// missing switch expression with initializer
		switch x := tc.input; {
		case testVar == 2: // not table-based
		case x == 10: // table-based
		case tc.want == x && x > packageVar: // table-based
		case x == testVar: // not table-based on its own, but table-based because in a chain below a table-based case
		default: // table-based because in a chain below a table-based case
		}

		// type switch on table-based variable, so all cases are table-based
		switch data := tc.anyData; data.(type) {
		case nil:
		case string:
		default:
		}

		// ======= switch statements on non-table-based expressions =======

		// disallowed variable as switch expression, so all cases are not table-based
		switch x := testVar; x {
		case 2: // not table-based (`testVar == 2`)
		case tc.input: // not table-based (`testVar == tc.input`)
		default: // not table-based
		}

		// neutral variable as switch expression
		switch packageConst {
		case 20: // not table-based (`packageConst == 20`)
		case testVar: // not table-based (`packageConst == testVar`)
		case tc.input: // table-based (`packageConst == tc.input`)
		}

		// type switch on non-table-based variable, so all cases are not table-based
		switch data := any("data"); data.(type) {
		case string:
		case int:
		default:
		}

		// ======= other switch statement behavior =======

		// variables that are reassigned inside a switch's initializer are treated the same as newly-defined ones
		var existingSwitchVar int
		switch existingSwitchVar = tc.input; existingSwitchVar {
		case testVar: // not table-based (`tc.input == testVar`)
		case 30: // table-based (`tc.input == 30`)
		default: // table-based because in a chain below a table-based case
		}

		// position of "default" case has no effect on table-based status
		switch tc.input {
		default: // table-based because the last regular case in the chain is table-based
		case 100: // table-based
		case 200: // not table-based on its own, but table-based because in a chain below a table-based case
		}

		// fallthrough has no effect on table-based status
		switch {
		case testVar == 10: // not table-based
		case testConst == 30: // not table-based
			fallthrough
		case tc.input == 10: // table-based
			fallthrough
		case testConst == 5: // not table-based on its own, but table-based because in a chain below a table-based case
			fallthrough
		default: // table-based because in a chain below a table-based case
		}

		// nesting behaves the same as if/else chains
		switch tc.input {
		case 1: // table-based
			switch testVar { // not table-based, but counted toward the length of its table-based parent
			case 2: // not table-based
				if tc.shouldErr { // table-based
				}
			default: // not table-based
				if tc.shouldErr { // table-based
				}
			}
		}
	}
}

func anotherHelper(t *testing.T) {
	if false {
		t.Fatalf("bad helper called")
	}
}

// TestConditionalLogic includes instances of complex logic inside table-based conditionals.
func TestConditionalLogic(t *testing.T) {
	tests := []scenario{
		{name: "test1", input: 1, want: 2},
	}
	for _, tc := range tests {
		// Outer subtest should NOT be penalized
		t.Run(tc.name, func(t *testing.T) {
			if tc.input > 0 {
				// Subtest in table-based conditional should be penalized
				t.Run("outer table-based", func(t *testing.T) {
					// Subtest contained within another subtest should not be counted at all
					t.Run("contained in subtest", func(t *testing.T) {})
					if tc.want < 0 {
						for range tc.want {
							// Subtest contained within another subtest should not be counted at all, even if it's inside multiple nested control flow statements
							t.Run("contained in subtest in nested conditional", func(t *testing.T) {})
						}
					}
					// Subtest (inside helper function) contained within another subtest should not be counted at all
					runScenariosSubtest(t, tests)

					if tc.want > 0 {
						// Subtest in table-based conditional, which is contained within another subtest, should be counted toward its parent but not penalized
						t.Run("inner table-based contained in subtest", func(t *testing.T) {
							if false {
								t.Errorf("Some error") // assertion depth 3
							} else {
								if true {
									anotherHelper(t) // delegated assertions don't count toward assertion depth
								}
							}
						})
					}
				})

				if packageVar == 0 {
					// Subtest in a conditional with a table-based ancestor should be penalized
					t.Run("conditional table-based ancestor", func(t *testing.T) {})
				}
				for range -1 {
					// Subtest in a loop with a table-based ancestor should be penalized
					t.Run("loop table-based ancestor", func(t *testing.T) {
						t.Errorf("Another error") // assertion depth 1
					})
				}
			}

			if packageVar < 0 {
				// Subtest in non-table-based conditional should NOT be penalized
				t.Run("non-table-based", func(t *testing.T) {
					if false {
						t.Errorf("Yet another error: %d", tc.want) // assertion depth 2
					}
				})
			}
		})
	}
}
