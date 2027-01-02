package opennfr_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
)

func exportedFunc(declaration *ast.FuncDecl) (string, bool) {
	name := declaration.Name.Name
	if declaration.Recv == nil {
		return name, declaration.Name.IsExported()
	}

	receiver := declaration.Recv.List[0].Type
	if star, ok := receiver.(*ast.StarExpr); ok {
		receiver = star.X
	}

	ident, ok := receiver.(*ast.Ident)
	if !ok || !ident.IsExported() {
		return "", false
	}

	return ident.Name + "." + name, declaration.Name.IsExported()
}

func exportedNames(file *ast.File) []string {
	var names []string

	for _, declaration := range file.Decls {
		switch declaration := declaration.(type) {
		case *ast.FuncDecl:
			if name, ok := exportedFunc(declaration); ok {
				names = append(names, name)
			}
		case *ast.GenDecl:
			for _, spec := range declaration.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					if spec.Name.IsExported() {
						names = append(names, spec.Name.Name)
					}
				case *ast.ValueSpec:
					for _, name := range spec.Names {
						if declaration.Tok == token.VAR && name.IsExported() {
							names = append(names, name.Name)
						}
					}
				}
			}
		}
	}

	return names
}

func TestPackage_ExportedNames(t *testing.T) {
	t.Parallel()

	want := []string{
		"Aggregation", "Code", "Decode", "Document", "Encode",
		"EvaluationReport", "EvaluationReport.MarshalJSON", "EvaluationReport.UnmarshalJSON",
		"EvaluationReport.Validate", "EvaluationReport.ValidateAgainst", "EvaluationReportSpec", "Evaluator",
		"InvalidError", "InvalidError.Error", "Metadata", "Op", "Outcome",
		"PathResult", "PercentileMethod", "Predicate", "PredicateResult", "Problem", "Reason", "Requirement",
		"RequirementResult", "RequirementSet", "RequirementSet.MarshalJSON", "RequirementSet.UnmarshalJSON",
		"RequirementSet.Validate", "RequirementSetRef", "RequirementSetSpec", "Run", "Selector",
		"Selector.MarshalJSON", "Selector.UnmarshalJSON", "Unit",
	}

	var got []string

	fset := token.NewFileSet()

	for _, path := range glob(t, "*.go") {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}

		got = append(got, exportedNames(file)...)
	}

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("exported names = %v, want %v", got, want)
	}
}
