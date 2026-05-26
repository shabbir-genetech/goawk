// Package ast re-exports goawk's internal/ast types via Go type aliases so
// external Go modules — which cannot import internal/... packages — can
// type-switch over awk AST nodes returned by parser.ParseProgram.
//
// This package contains no logic of its own. Every name here is an alias
// for the identically-named export from internal/ast; type assertions and
// field accesses against the re-exported names behave exactly as if you
// were inside the goawk module.
package ast

import "github.com/benhoyt/goawk/internal/ast"

// Interfaces.
type (
	Node = ast.Node
	Expr = ast.Expr
	Stmt = ast.Stmt
)

// Top-level structural nodes.
type (
	Program  = ast.Program
	Action   = ast.Action
	Function = ast.Function
	Stmts    = ast.Stmts
)

// Expression nodes.
type (
	FieldExpr      = ast.FieldExpr
	NamedFieldExpr = ast.NamedFieldExpr
	UnaryExpr      = ast.UnaryExpr
	BinaryExpr     = ast.BinaryExpr
	InExpr         = ast.InExpr
	CondExpr       = ast.CondExpr
	NumExpr        = ast.NumExpr
	StrExpr        = ast.StrExpr
	RegExpr        = ast.RegExpr
	VarExpr        = ast.VarExpr
	IndexExpr      = ast.IndexExpr
	AssignExpr     = ast.AssignExpr
	AugAssignExpr  = ast.AugAssignExpr
	IncrExpr       = ast.IncrExpr
	CallExpr       = ast.CallExpr
	UserCallExpr   = ast.UserCallExpr
	MultiExpr      = ast.MultiExpr
	GetlineExpr    = ast.GetlineExpr
	GroupingExpr   = ast.GroupingExpr
)

// Statement nodes.
type (
	PrintStmt    = ast.PrintStmt
	PrintfStmt   = ast.PrintfStmt
	ExprStmt     = ast.ExprStmt
	IfStmt       = ast.IfStmt
	ForStmt      = ast.ForStmt
	ForInStmt    = ast.ForInStmt
	WhileStmt    = ast.WhileStmt
	DoWhileStmt  = ast.DoWhileStmt
	BreakStmt    = ast.BreakStmt
	ContinueStmt = ast.ContinueStmt
	NextStmt     = ast.NextStmt
	NextfileStmt = ast.NextfileStmt
	ExitStmt     = ast.ExitStmt
	DeleteStmt   = ast.DeleteStmt
	ReturnStmt   = ast.ReturnStmt
	BlockStmt    = ast.BlockStmt
)

// Errors.
type PositionError = ast.PositionError

// IsLValue reports whether expr can appear on the left-hand side of an
// assignment or as the target of ++/--.
func IsLValue(expr Expr) bool { return ast.IsLValue(expr) }
