package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestModuleIsolation 模块间禁止直接 import。
//
// 规则（module-conventions.md / AGENTS.md 红线）：internal/{a} 与 example/{b}
// 之间禁止互相导入源码；跨模块协作只能走端口 + ACL + app/wire.go 装配。
// 同时禁止任何代码导入 internal/_template（骨架模板，不是可用模块）。
func TestModuleIsolation(t *testing.T) {
	root := repoRoot(t)
	moduleRoots := listModuleRoots(t, filepath.Join(root, "internal"), filepath.Join(root, "example"))

	var violations []violation
	for _, root := range moduleRoots {
		self := filepath.Base(root)
		iterGoFiles(t, root, func(path string) {
			specs, parseErrs := parseImports(t, path)
			violations = append(violations, parseErrs...)
			for _, spec := range specs {
				rest, ok := strings.CutPrefix(spec.path, modulePath+"/")
				if !ok {
					continue
				}
				parts := strings.Split(rest, "/")
				if len(parts) < 2 || (parts[0] != "internal" && parts[0] != "example") {
					continue
				}
				name := parts[1]
				switch {
				case name == "_template":
					violations = append(violations, violation{
						file: path, line: spec.line,
						msg: "禁止导入骨架模板 internal/_template: " + spec.path,
					})
				case name != self:
					violations = append(violations, violation{
						file: path, line: spec.line,
						msg: "模块间禁止直接 import，跨模块协作走端口 + ACL + app/wire.go 装配: " + spec.path,
					})
				}
			}
		})
	}

	reportViolations(t, "模块隔离", violations)
}
