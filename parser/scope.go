package parser

import (
	"github.com/grafana/sobek/ast"
	"github.com/grafana/sobek/unistring"
)

type _scope struct {
	outer             *_scope
	allowIn           bool
	allowLet          bool
	allowImportExport bool
	inIteration       bool
	inSwitch          bool
	inFuncParams      bool
	inFunction        bool
	inAsync           bool
	allowAwait        bool
	allowYield        bool
	declarationList   []*ast.VariableDeclaration
	importEntries     []*ast.ImportDeclaration
	exportEntries     []*ast.ExportDeclaration
	hasTLA            bool

	labels []unistring.String
}

func (self *_parser) openScope() {
	self.scope = &_scope{
		outer:   self.scope,
		allowIn: true,
	}
}

func (self *_parser) closeScope() {
	self.scope = self.scope.outer
}

func (self *_scope) declare(declaration *ast.VariableDeclaration) {
	self.declarationList = append(self.declarationList, declaration)
}

// markTopLevelAwait records that the module being parsed uses top-level await.
// Both an await expression and a for await statement suspend module evaluation,
// so both must set the flag on the outermost non-function scope.
func (self *_parser) markTopLevelAwait() {
	scope := self.scope
	for scope != nil {
		if scope.inFunction {
			return
		}
		if scope.outer == nil {
			scope.hasTLA = true
			return
		}
		scope = scope.outer
	}
}

func (self *_scope) hasLabel(name unistring.String) bool {
	for _, label := range self.labels {
		if label == name {
			return true
		}
	}
	if self.outer != nil && !self.inFunction {
		// Crossing a function boundary to look for a label is verboten
		return self.outer.hasLabel(name)
	}
	return false
}
