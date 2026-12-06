package architecture

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// TestDomainLayerZeroDependency 领域层零外部依赖。
//
// 规则（ddd-architecture.md）：domain 只允许导入标准库。
// 判定方式：import 路径首段含「.」即为第三方或本仓库包（fmt/net/http 等标准库首段不含点），
// 因此 gin、gorm、redis、jwt 以及 github.com/example/dd-frame 的任何内部包都会命中。
func TestDomainLayerZeroDependency(t *testing.T) {
	root := repoRoot(t)
	var violations []violation
	moduleRoots := listModuleRoots(t, filepath.Join(root, "internal"), filepath.Join(root, "example"))

	for _, mod := range moduleRoots {
		domainDir := filepath.Join(mod, "domain")
		iterGoFiles(t, domainDir, func(path string) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				violations = append(violations, violation{file: path, msg: "解析失败: " + err.Error()})
				return
			}
			for _, spec := range f.Imports {
				imp := unquote(spec.Path.Value)
				if isExternal(imp) {
					violations = append(violations, violation{
						file: path,
						line: fset.Position(spec.Pos()).Line,
						msg:  "领域层禁止导入非标准库包: " + imp,
					})
				}
			}
		})
	}

	reportViolations(t, "domain 零外部依赖", violations)
}
