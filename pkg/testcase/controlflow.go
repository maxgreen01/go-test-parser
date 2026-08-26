package testcase

import (
	"go/ast"
	"log/slog"
	"slices"

	"github.com/dave/dst"
	"github.com/maxgreen01/go-test-analyzer/pkg/asttools"
	"github.com/maxgreen01/go-test-analyzer/pkg/features"
)

// ControlFlowStatement represents a generic control flow statement (e.g. a loop or if/else chain) detected inside a test case.
type ControlFlowStatement interface {
	// GetDstStmt returns the underlying DST statement representing this control flow statement.
	GetDstStmt() dst.Stmt

	// GetNestedStmts returns the nested control flow statements within this statement, if any.
	GetNestedStmts() []ControlFlowStatement

	// GetFeatureSets returns the metadata feature sets associated with this control flow statement, if any.
	GetFeatureSets() []features.FeatureSet

	// GetLength returns the number of DST statements (of any kind) inside this control flow statement, NOT including nested statements.
	GetLength() int

	// GetEnclosingFunction returns the outermost AST function enclosing this control flow statement.
	GetEnclosingFunction() ast.Node
}

// Detects and analyzes all control flow statements (without restricting to a specific type) inside the scenario runner loop of
// a table-driven test case, including statements found in expanded function calls.
func AnalyzeControlFlow(tc *TestCase, scenarioSet *ScenarioSet, parsedStmts []*ExpandedStatement) []ControlFlowStatement {
	cfs := analyzeRunnerControlFlow(tc, scenarioSet, parsedStmts, false, true)
	if cfs == nil {
		return []ControlFlowStatement{}
	}
	return cfs
}

// countHelperLength determines whether the control flow analysis should count statements inside helper functions toward statement length.
// This corresponds to the controlFlowAnalyzer's `countHelperLength` field, but is used in the complexity analysis too.
// Intentionally disabled because this makes statement length harder to work with.
const countHelperLength = false

// Performs the control flow analysis on the scenario runner loop of a table-driven test case.
// Returns the results of the analysis, or `nil` if the analysis could not be performed.
func analyzeRunnerControlFlow(tc *TestCase, scenarioSet *ScenarioSet, parsedStmts []*ExpandedStatement, analyzeConditionals bool, analyzeControlFlow bool) []ControlFlowStatement {
	if scenarioSet == nil || scenarioSet.Runner == nil /* || !scenarioSet.IsTableDriven() */ { // FIXME maybe re-add the table-driven check here
		// Not table-driven
		return nil
	}
	// Find the ExpandedStatement containing the scenario runner loop, noting that it might not have
	// its own corresponding ExpandedStatement struct, e.g. if it's inside a nested loop in the original test function.
	// todo CLEANUP this would be made slightly easier if ExpandedStatements were stored in the ScenarioSet directly
	runnerExpanded := FindEnclosingExpandedStmt(scenarioSet.Runner, parsedStmts, tc)
	if runnerExpanded == nil {
		return nil
	}

	cfa := &controlFlowAnalyzer{
		tc:                  tc,
		scenarioSet:         scenarioSet,
		analyzeConditionals: analyzeConditionals,
		analyzeControlFlow:  analyzeControlFlow,
		countHelperLength:   countHelperLength,
		nodeToExpanded:      BuildNodeMap(runnerExpanded),
	}

	// Use the runner loop itself as the root for the analysis, even though the `nodeToExpanded` map is built from its enclosing ExpandedStatement
	return cfa.walk(scenarioSet.Runner, nil, make(map[dst.Node]bool))
}

// filterTyped returns a new slice containing only the ControlFlowStatements that can be asserted to a given concrete type,
// with all elements being cast to that type.
func filterTyped[T ControlFlowStatement](statements []ControlFlowStatement) []T {
	var result []T
	for _, stmt := range statements {
		if typed, ok := stmt.(T); ok {
			result = append(result, typed)
		}
	}
	return result
}

// BubbleUpFeatures bubbles up detected metadata features from nested control flow statements' feature sets to the provided parent.
func BubbleUpFeatures(parentFeatures *features.FeatureSet, nested []ControlFlowStatement) {
	// Bubble up features and delegated status from nested statements
	for _, child := range nested {
		for _, childFS := range child.GetFeatureSets() {
			features.BubbleUp(parentFeatures, childFS)
		}
	}
}

// TotalLength returns the total number of statements in the given control flow statement, including inside nested statements.
// If `countHelperLength == false`, the nested control flow statements detected outside the given statement's outermost enclosing
// function will not be counted toward the total length.
func TotalLength(cfs ControlFlowStatement, countHelperLength bool) int {
	return totalLengthFiltered(cfs, cfs.GetEnclosingFunction(), countHelperLength)
}

// totalLengthFiltered recursively calculates the total length of a control flow statement, optionally ignoring nested statements
// that are outside the given parent function.
func totalLengthFiltered(cfs ControlFlowStatement, parentOuterFunc ast.Node, countHelperLength bool) int {
	total := cfs.GetLength()
	for _, nested := range cfs.GetNestedStmts() {
		if !countHelperLength && parentOuterFunc != nil && nested.GetEnclosingFunction() != parentOuterFunc {
			// Ignore statements defined outside the given parent function
			continue
		}
		total += totalLengthFiltered(nested, parentOuterFunc, countHelperLength)
	}
	return total
}

// MaxDepth returns the maximum depth of nested control flow statements inside the given statement.
// Returns 0 if there are no nested statements, and increments by 1 for each level of nesting.
func MaxDepth(cfs ControlFlowStatement) int {
	maxDepth := 0
	for _, nested := range cfs.GetNestedStmts() {
		maxDepth = max(maxDepth, 1+MaxDepth(nested))
	}
	return maxDepth
}

// controlFlowAnalyzer encapsulates the settings and other relevant information needed to analyze control flow statements.
type controlFlowAnalyzer struct {
	tc                  *TestCase    // The test case under analysis
	scenarioSet         *ScenarioSet // Information about the table-driven aspect of the test being analyzed
	analyzeLoops        bool         // Whether to analyze loops
	analyzeConditionals bool         // Whether to analyze conditionals
	analyzeControlFlow  bool         // Whether to analyze the unified control flow (no filtering by type)
	countHelperLength   bool         // Whether to count statements detected outside a control flow statement's enclosing package-level function toward their length

	nodeToExpanded map[dst.Node]*ExpandedStatement // Mapping of DST nodes to their corresponding ExpandedStatements, used for expanding function calls
}

// Returns whether the given AST or DST node represents an active control flow statement
// that is being analyzed under the current controlFlowAnalyzer configuration.
func (cfa *controlFlowAnalyzer) isControlFlowActive(node any) bool {
	if node == nil {
		return false
	}

	if cfa.analyzeLoops || cfa.analyzeControlFlow {
		switch node.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *dst.ForStmt, *dst.RangeStmt:
			return true
		}
	}
	if cfa.analyzeConditionals || cfa.analyzeControlFlow {
		switch node.(type) {
		case *ast.IfStmt, *dst.IfStmt:
			return true
		}
	}
	if cfa.analyzeControlFlow {
		switch node.(type) {
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *dst.SwitchStmt, *dst.TypeSwitchStmt:
			return true
		}
	}

	return false
}

// Recursively inspects a DST node and its children (including expanded function calls) to detect control flow statements and
// metadata features. Only saves control flow statements with types corresponding to the specified controlFlowAnalyzer configuration.
// Returns a slice of all detected top-level (non-nested) control flow statements, with nested statements stored within their parents.
//
// Expects that the controlFlowAnalyzer has already been initialized with the necessary context. Uses a map for avoiding control flow
// statements that have already been analyzed.
func (cfa *controlFlowAnalyzer) walk(root dst.Node, parentFeatures *features.FeatureSet, seenCFS map[dst.Node]bool) []ControlFlowStatement {
	var results []ControlFlowStatement

	// Walk the expanded statement tree and inspect each non-nil node within each statement.
	WalkExpanded(root, cfa.nodeToExpanded, func(node dst.Node) bool {
		// Count the number of statements encountered
		var countClauses bool
		if stmt, ok := node.(dst.Stmt); ok && parentFeatures != nil {
			counted := cfa.CountStatement(stmt, parentFeatures)
			switch node.(type) {
			case *dst.IfStmt, *dst.SwitchStmt, *dst.TypeSwitchStmt:
				// Even though the root statement was counted, the other clauses/cases themselves won't be counted here because
				// they're only visited inside the relevant creation functions. Instead, we manually count them below.
				if counted {
					countClauses = true
				}
			}
		}

		// Check any nodes that aren't active control flow statements for metadata features, but nothing more specific
		if !cfa.isControlFlowActive(node) {
			if parentFeatures != nil {
				RegisterNode(parentFeatures, node, cfa.tc, cfa.nodeToExpanded)
			}
			// Continue descending to search for additional control flow statements
			return true
		}

		// Inspect active control flow statements

		if seenCFS[node] {
			return false // Skip already-analyzed control flow statement entirely
		}
		seenCFS[node] = true

		// Analyze the control flow statement and detect any children using recursion
		var extraClauses int
		switch node := node.(type) {
		case *dst.RangeStmt, *dst.ForStmt:
			loop := CreateLoop(node.(dst.Stmt), cfa)
			results = append(results, loop)
		case *dst.IfStmt:
			ifStmt := CreateIfStmt(node, cfa)
			results = append(results, ifStmt)
			// The root IfStmt clause has already been counted, but the other (n-1) clauses haven't been counted toward the parent's length
			extraClauses = len(ifStmt.Clauses) - 1
		case *dst.SwitchStmt, *dst.TypeSwitchStmt:
			switchStmt := CreateSwitchStmt(node.(dst.Stmt), cfa)
			results = append(results, switchStmt)
			// The SwitchStmt itself has already been counted, but none of the case clauses have been counted toward the parent's length
			extraClauses = len(switchStmt.Cases)
		default:
			slog.Error("Encountered an active control flow statement with an unexpected type", "type", node)
		}

		if parentFeatures != nil && countClauses {
			parentFeatures.Length += extraClauses
		}
		// Stop inspecting descendants because all of the statement's children have already been processed recursively
		return false

	})

	return results
}

// Inspects a list of statement or expression nodes to detect control flow statements and metadata features, which is especially useful
// for detecting statements that are nested inside another control flow statement. Returns all detected control flow statements as a
// a single consolidated slice, and registers metadata features to the provided parent.
//
// Automatically performs each analysis using a fresh `seen` map to avoid saving duplicate statements within a single parent while
// allowing repeats among different parents.
func (cfa *controlFlowAnalyzer) analyzeNested(nodes []dst.Node, parentFeatures *features.FeatureSet) []ControlFlowStatement {
	var results []ControlFlowStatement
	for _, node := range nodes {
		if node == nil {
			continue
		}
		nodeResults := cfa.walk(node, parentFeatures, make(map[dst.Node]bool))
		results = append(results, nodeResults...)
	}
	return results
}

// TODO SOON / MAYBE - make this into a `FeatureSet` method once we can separate it from TestCase circular dependency
// CountStatement increments the length of the given FeatureSet if the statement matches the required conditions.
// This verifies that the statement originates from inside the control flow body, can ignore statements defined
// outside the control flow statement's function (based on the cfa configuration), and ignores statements nested
// inside another active control flow statement. Returns true if the statement was counted, false otherwise.
func (cfa *controlFlowAnalyzer) CountStatement(stmt dst.Stmt, featureSet *features.FeatureSet) bool {
	if stmt == nil || featureSet == nil {
		return false
	}

	switch s := stmt.(type) {
	case *dst.BlockStmt, *dst.CommClause, *dst.EmptyStmt:
		// Skip block containers from being counted directly
		return false
	case *dst.ExprStmt:
		// Skip dummy ExprStmt wrappers created during expansion, which don't have corresponding AST nodes
		if cfa.tc.DstToAst(s) == nil {
			return false
		}
	}

	// Make sure this statement was somehow called from inside the control flow statement's body block. If the statement is directly inside the body block,
	// then the loop will break on the first iteration. If the statement is inside an expanded function call, then the loop will traverse the statement's
	// parents until it finds a statement (e.g. function call site) that is located somewhere inside the control flow statement's body block. This avoids
	// counting statements that appear in the header of a control flow statement, and statements that are outside the control flow statement entirely.

	// First, check the DST statement in case it doesn't have a corresponding ExpandedStatement
	anchoredInBody := asttools.IsNodeInside(cfa.tc.DstToAst(stmt), featureSet.BodyBlock)
	// Next, check the corresponding ExpandedStatement and traverse its ancestors
	for curr := cfa.nodeToExpanded[stmt]; curr != nil; curr = curr.Parent {
		if anchoredInBody || asttools.IsNodeInside(cfa.tc.DstToAst(UnwrapExprStmt(curr.Stmt)), featureSet.BodyBlock) {
			// The statement (or an ancestor) was found inside the body block
			anchoredInBody = true
			break
		}
	}
	if !anchoredInBody {
		return false
	}

	astNode := cfa.tc.DstToAst(stmt)
	if astNode == nil {
		return false
	}
	// Ignore statements defined outside the control flow statement's enclosing package-level function, unless `countHelperLength` is enabled
	if !cfa.countHelperLength && !asttools.IsNodeInside(astNode, featureSet.OuterEnclosingFunc) {
		return false
	}

	// Check that the statement is directly inside the control flow statement's body or an expanded function body,
	// and not nested inside another active control flow statement.

	// Find all the statement's structural parents
	path := asttools.GetEnclosingNodes(astNode.Pos(), cfa.tc.GetPackageFiles())
	stmtIdx := slices.Index(path, astNode)
	if stmtIdx == -1 {
		return false
	}

	// Traverse the statement's ancestors, breaking once the nearest active control flow statement or function is found.
	// Skip the statement itself (`path[0]`) so that nested control flow statements will be counted correctly within their parent.
	// Increment the parent's length if the statement isn't nested inside another active control flow statement.
	for _, ancestor := range path[stmtIdx+1:] {
		if ancestor == featureSet.BodyBlock {
			// The statement's nearest active control flow statement is the current parent
			featureSet.Length++
			return true
		}
		switch ancestor.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			// The statement is part of an expanded function's body and isn't inside a different active control flow statement
			featureSet.Length++
			return true
		}
		if cfa.isControlFlowActive(ancestor) {
			// The statement is part of an active control flow statement that isn't the current parent,
			// so it should've already been counted toward that other control flow statement's length.
			break
		}
	}
	return false
}
