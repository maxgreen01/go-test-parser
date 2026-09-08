package testcase

import (
	"encoding/json"
	"go/ast"

	"github.com/dave/dst"
	"github.com/maxgreen01/go-test-analyzer/pkg/asttools"
	"github.com/maxgreen01/go-test-analyzer/pkg/features"
)

// SwitchStmt represents a switch statement (expression switch or type switch) detected in a table-driven test.
// This primarily serves as a container of SwitchCase elements, which store more detailed information about the individual cases.
type SwitchStmt struct {
	Content          string                      `json:"content"`             // The DST code of the full statement, converted to a string
	TotalLength      int                         `json:"totalLength"`         // Total number of statements in this switch, including inside nested statements
	Target           string                      `json:"target,omitempty"`    // String representation of the statement's initializer and expression
	Variables        []*VarBehavior              `json:"variables,omitempty"` // Variables and fields used in the statement's initializer or expression, if any
	Cases            []*SwitchCase               `json:"cases"`               // List of all cases in the switch
	stmt             dst.Stmt                    `json:"-"`                   // Underlying DST node (*dst.SwitchStmt or *dst.TypeSwitchStmt)
	initVarStatuses  map[string]tableBasedStatus `json:"-"`                   // Tracks the table-based status of variables assigned in the statement's initializer and expression, if any
	expressionStatus tableBasedStatus            `json:"-"`                   // The table-based status of the switch statement's expression
}

// Compile-time interface check
var _ ControlFlowStatement = (*SwitchStmt)(nil)

// Creates a SwitchStmt instance representing a switch statement, and analyzes the cases' inner statements in a depth-first traversal
func CreateSwitchStmt(stmt dst.Stmt, cfa *controlFlowAnalyzer) *SwitchStmt {
	switchStmt := &SwitchStmt{
		Content:         asttools.NodeToString(stmt),
		stmt:            stmt,
		initVarStatuses: make(map[string]tableBasedStatus),
	}

	// Extract information about the switch statement's initializer and expression
	var initStmt dst.Stmt
	var expression dst.Node
	var body *dst.BlockStmt
	switch s := stmt.(type) {
	case *dst.SwitchStmt:
		initStmt = s.Init
		expression = s.Tag
		body = s.Body
	case *dst.TypeSwitchStmt:
		initStmt = s.Init
		expression = s.Assign
		body = s.Body
	default:
		return switchStmt
	}

	// Detect all the variables in the initializer and tag (or type switch assignment) and save the results so the clauses can use them
	if initStmt != nil {
		switchStmt.Target = asttools.NodeToString(initStmt) + "; "
		nodeBehaviors, _ := analyzeConditionInit(initStmt, cfa, stmt, stmt, switchStmt.initVarStatuses)
		switchStmt.Variables = mergeVarBehaviors(switchStmt.Variables, nodeBehaviors...)
	}
	if expression != nil {
		switchStmt.Target += asttools.NodeToString(expression)
		nodeBehaviors, exprStatus := analyzeConditionInit(expression, cfa, stmt, stmt, switchStmt.initVarStatuses)
		switchStmt.Variables = mergeVarBehaviors(switchStmt.Variables, nodeBehaviors...)
		switchStmt.expressionStatus = exprStatus // Specifically save the table-based status of the target expression
	}

	// Analyze the statements within each case
	if body != nil {
		for _, item := range body.List {
			if caseClause, ok := item.(*dst.CaseClause); ok {
				sc := CreateSwitchCase(caseClause, switchStmt, cfa)
				switchStmt.Cases = append(switchStmt.Cases, sc)
			}
		}
	}

	// For switch statements, clauses are evaluated top-to-bottom identically to an if/else chain.
	// This means that a case's table-based status should propagate downward within the statements in the same way as with if/else chains.
	// The default case (regardless of position) is only run if none of the other cases match, so its table-based status is determined by
	// the status of the last non-default case.
	foundTableBasedCase := false
	var defaultCase *SwitchCase
	for _, sc := range switchStmt.Cases {
		if sc.Type == SwitchCaseTypeDefault {
			defaultCase = sc
			continue
		}
		if foundTableBasedCase {
			sc.IsTableBased = true
		}
		if sc.IsTableBased {
			foundTableBasedCase = true
		}
	}
	if defaultCase != nil && foundTableBasedCase {
		defaultCase.IsTableBased = true
	}

	// Populate computed fields based on other analysis results
	switchStmt.TotalLength = TotalLength(switchStmt, cfa.countHelperLength)

	return switchStmt
}

// GetDstStmt returns the underlying DST statement representing this control flow statement.
func (ss *SwitchStmt) GetDstStmt() dst.Stmt {
	return ss.stmt
}

// GetNestedStmts returns the nested control flow statements within this statement.
// Note: Even though SwitchCase implements ControlFlowStatement, this intentionally flattens and aggregates clauses to avoid double-counting metrics during traversal.
func (ss *SwitchStmt) GetNestedStmts() []ControlFlowStatement {
	var nested []ControlFlowStatement
	for _, sc := range ss.Cases {
		nested = append(nested, sc.GetNestedStmts()...)
	}
	return nested
}

// GetFeatureSets returns the metadata feature sets associated with this control flow statement.
// Note: Even though SwitchCase implements ControlFlowStatement, this intentionally flattens and aggregates clauses to avoid double-counting metrics during traversal.
func (ss *SwitchStmt) GetFeatureSets() []features.FeatureSet {
	var featureSets []features.FeatureSet
	for _, sc := range ss.Cases {
		featureSets = append(featureSets, sc.GetFeatureSets()...)
	}
	return featureSets
}

// GetLength returns the number of DST statements inside this control flow statement, NOT including nested statements.
// Note: Even though SwitchCase implements ControlFlowStatement, this intentionally flattens and aggregates clauses to avoid double-counting metrics during traversal.
func (ss *SwitchStmt) GetLength() int {
	length := 0
	for _, sc := range ss.Cases {
		length += sc.GetLength()
	}
	return length
}

// GetEnclosingFunction returns the outermost AST function enclosing this control flow statement.
// Note: Even though SwitchCase implements ControlFlowStatement, this intentionally flattens and aggregates clauses to avoid double-counting metrics during traversal.
func (ss *SwitchStmt) GetEnclosingFunction() ast.Node {
	if len(ss.Cases) == 0 {
		return nil
	}
	return ss.Cases[0].GetEnclosingFunction()
}

// ================================================================================================

// SwitchCase represents one case of a switch statement detected in a table-driven test.
type SwitchCase struct {
	Type                SwitchCaseType         `json:"type"`                 // Type of this case (case or default)
	Expression          string                 `json:"expression,omitempty"` // String representation of the "condition" expression(s), if any
	Variables           []*VarBehavior         `json:"variables,omitempty"`  // Variables and fields used in the "condition" expression, if any
	IsTableBased        bool                   `json:"isTableBased"`         // Whether the case represents table-based conditional logic
	features.FeatureSet                        // Detected metadata features, embedded because it saves an unnecessary layer of nesting
	NestedStatements    []ControlFlowStatement `json:"nestedStatements,omitempty"` // Additional control flow statements that are contained within this branch, if any

	stmt *dst.CaseClause `json:"-"` // Underlying DST node
}

// Compile-time interface check
var _ ControlFlowStatement = (*SwitchCase)(nil)

// Creates a SwitchCase instance representing a single branch of a switch statement, and analyzes the case's inner statements in a depth-first
// traversal to detect nested control flow statements and metadata features.
func CreateSwitchCase(clauseStmt *dst.CaseClause, parentSwitch *SwitchStmt, cfa *controlFlowAnalyzer) *SwitchCase {
	enclosingFuncs, _ := cfa.tc.GetEnclosingFunctions(clauseStmt)
	caseType := SwitchCaseTypeCase
	if clauseStmt.List == nil {
		caseType = SwitchCaseTypeDefault
	}
	sc := &SwitchCase{
		Type:       caseType,
		FeatureSet: features.NewFeatureSet(cfa.tc.GetNodeScope(clauseStmt), enclosingFuncs, !cfa.tc.IsWithinTestFunction(clauseStmt)),
		stmt:       clauseStmt,
	}
	sc.BodyBlock = cfa.tc.DstToAst(clauseStmt).(*ast.CaseClause)

	// Analyze variables in the condition expressions
	var combinedCond string
	for i, expr := range clauseStmt.List {
		if i > 0 {
			combinedCond += ", "
		}
		combinedCond += asttools.NodeToString(expr)
	}
	sc.Expression = combinedCond
	sc.Variables, sc.IsTableBased = analyzeSwitchCaseCondition(clauseStmt, parentSwitch, cfa)

	// Manually search for nested statements
	var bodyNodes []dst.Node
	for _, stmt := range clauseStmt.Body {
		bodyNodes = append(bodyNodes, stmt)
	}
	sc.NestedStatements = cfa.analyzeNested(bodyNodes, &sc.FeatureSet)

	// Bubble up detected metadata features from nested control flow statements
	BubbleUpFeatures(&sc.FeatureSet, sc.NestedStatements)

	// Populate computed fields based on other analysis results
	sc.TotalLength = TotalLength(sc, cfa.countHelperLength)

	return sc
}

// GetDstStmt returns the underlying DST statement representing this control flow statement.
func (c *SwitchCase) GetDstStmt() dst.Stmt {
	return c.stmt
}

// GetNestedStmts returns the nested control flow statements within this statement.
func (c *SwitchCase) GetNestedStmts() []ControlFlowStatement {
	return c.NestedStatements
}

// GetFeatureSets returns the metadata feature sets associated with this control flow statement.
func (c *SwitchCase) GetFeatureSets() []features.FeatureSet {
	return []features.FeatureSet{c.FeatureSet}
}

// GetLength returns the number of DST statements inside this control flow statement, NOT including nested statements.
func (c *SwitchCase) GetLength() int {
	return c.Length
}

// GetEnclosingFunction returns the outermost AST function enclosing this control flow statement.
func (c *SwitchCase) GetEnclosingFunction() ast.Node {
	return c.OuterEnclosingFunc
}

// Analyzes a switch case's expressions ("conditions") to extract any variables that are used and classify their behavior.
// Also checks whether the case represents table-based logic based on the variables it involves, and the type of switch it's a part of.
func analyzeSwitchCaseCondition(caseClause *dst.CaseClause, parentSwitch *SwitchStmt, cfa *controlFlowAnalyzer) ([]*VarBehavior, bool) {
	var behaviors []*VarBehavior
	isTableBased := false

	switch s := parentSwitch.stmt.(type) {
	case *dst.SwitchStmt:
		// For an expression switch, the case expressions can contain variables and are compared by equality
		// to the switch's tag expression. This means we need to treat each case expression as an implicit
		// `==` operation with the tag expression, whose table-based status was already determined.
		for _, expr := range caseClause.List {
			// Split the condition by logical operators for the table-based check, then analyze each of them and merge their results
			for _, exprPart := range splitByLogicalOp(expr) {
				partBehaviors, partTableBased := analyzeConditionPart(exprPart, cfa, caseClause, parentSwitch.stmt, parentSwitch.initVarStatuses)
				behaviors = mergeVarBehaviors(behaviors, partBehaviors...)

				// If a tag was defined, its table-based status needs to be combined with the case expression's status since they're
				// implicitly part of the same comparison operation
				if s.Tag != nil {
					partTableBased = parentSwitch.expressionStatus.Combine(partTableBased)
				}
				isTableBased = isTableBased || partTableBased == tableBasedStatusTableBased
			}
		}
	case *dst.TypeSwitchStmt:
		// For a type switch, the case expressions are types instead of values, so they can't contain variables.
		// Because of this, the table-based status of each clause is determined exclusively by the status of the
		// expression being switched on.
		isTableBased = parentSwitch.expressionStatus == tableBasedStatusTableBased
	}

	return behaviors, isTableBased
}

// ================================================================================================

// SwitchCaseType represents the type of a switch case.
type SwitchCaseType int

const (
	SwitchCaseTypeNone    SwitchCaseType = iota
	SwitchCaseTypeCase                   // A "case" block
	SwitchCaseTypeDefault                // A "default" block
)

func (sct SwitchCaseType) String() string {
	switch sct {
	case SwitchCaseTypeCase:
		return "case"
	case SwitchCaseTypeDefault:
		return "default"
	default:
		return "none"
	}
}

func (sct SwitchCaseType) MarshalJSON() ([]byte, error) {
	return json.Marshal(sct.String())
}

func (sct *SwitchCaseType) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	switch str {
	case "case":
		*sct = SwitchCaseTypeCase
	case "default":
		*sct = SwitchCaseTypeDefault
	default:
		*sct = SwitchCaseTypeNone
	}
	return nil
}
