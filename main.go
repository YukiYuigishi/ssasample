package main

import (
	"go/types"
	"os"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/analysis/singlechecker"
	"golang.org/x/tools/go/ssa"
)

var Analyzer = &analysis.Analyzer{
	Name: "sentinelsample",
	Doc:  "reports functions that return known sentinel errors",
	Requires: []*analysis.Analyzer{
		buildssa.Analyzer,
	},
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	result := pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA)
	for _, fn := range result.SrcFuncs {
		if fn == nil || fn.Blocks == nil {
			continue
		}
		_, _ = fn.WriteTo(os.Stdout)
	}
	for _, fn := range result.SrcFuncs {
		if fn == nil || fn.Blocks == nil {
			continue
		}
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				ret, ok := instr.(*ssa.Return)
				if !ok {
					continue
				}
				for _, res := range ret.Results {
					globals := traceSentinels(res, map[ssa.Value]bool{}, map[*types.Var]bool{})
					for _, g := range globals {
						pass.Reportf(ret.Pos(), "%s returns sentinel %s", fn.Name(), g.Name())
					}
				}
			}
		}
	}
	return nil, nil
}

func traceSentinels(v ssa.Value, seen map[ssa.Value]bool, found map[*types.Var]bool) []*types.Var {
	if v == nil || seen[v] {
		res := make([]*types.Var, 0, len(found))
		for k := range found {
			res = append(res, k)
		}
		return res
	}
	seen[v] = true

	switch x := v.(type) {
	case *ssa.Global:
		if obj, ok := x.Object().(*types.Var); ok {
			if isErrorType(obj.Type()) {
				found[obj] = true
			}
		}
	case *ssa.Phi:
		for _, edge := range x.Edges {
			traceSentinels(edge, seen, found)
		}
	case *ssa.UnOp:
		traceSentinels(x.X, seen, found)
	case *ssa.Extract:
		traceSentinels(x.Tuple, seen, found)
	case *ssa.Call:
		if b, ok := x.Call.Value.(*ssa.Builtin); ok {
			_ = b
		}
	}

	res := make([]*types.Var, 0, len(found))
	for k := range found {
		res = append(res, k)
	}
	return res
}

func isErrorType(t types.Type) bool {
	// Get the predeclared `error` interface from universe
	et := types.Universe.Lookup("error").Type()
	iface, ok := et.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	// Directly implements?
	if types.Implements(t, iface) {
		return true
	}
	// Pointer to type might implement it (common for named concrete types)
	if types.Implements(types.NewPointer(t), iface) {
		return true
	}
	return false
}

func main() {
	singlechecker.Main(Analyzer)
}

// Example target code:
//
//	package sample
//
//	import "errors"
//
//	var ErrNotFound = errors.New("not found")
//
//	func Fetch(id int) error {
//	    var err error
//	    if id <= 0 {
//	        err = ErrNotFound
//	    }
//	    return err
//	}
//
// Run:
//
//	go run ./ssa_analysis_sample.go ./path/to/package
//
// This reports the function because SSA turns the return value into a value graph
// and the analyzer traces it back to the global sentinel.
// var _ = fmt.Printf
// var _ = ast.File{}
// var _ = os.Stdin
