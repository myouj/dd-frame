// Package architecture 把 AGENTS.md 的架构红线固化为会失败的测试。
//
// 这些守卫是机器门禁：违规即 make ci 失败，不依赖 AI 或人工自觉。
// 规则与 .agent/rules/ddd-architecture.md、module-conventions.md 保持一致，
// 修改红线时必须同步更新这里。
package architecture

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/example/dd-frame"

// repoRoot 返回仓库根目录（go test 的 cwd 是包目录，相对路径不可靠）
func repoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法定位 tests/architecture 目录")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}

// violation 表示一次守卫检查命中的违规
type violation struct {
	file string
	line int
	msg  string
}

func (v violation) String() string { return v.file + ":" + strconv.Itoa(v.line) + " " + v.msg }

// iterGoFiles 遍历 root 下的 .go 文件；跳过 `_` 前缀目录（不参与构建）与 vendor
func iterGoFiles(t *testing.T, root string, fn func(path string)) {
	t.Helper()
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("目录不存在 %s: %v", root, err)
	}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if strings.HasPrefix(name, "_") || name == "vendor" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") {
			fn(path)
		}
		return nil
	})
}

// importSpec 一个 import 声明：路径 + 所在行
type importSpec struct {
	path string
	line int
}

// parseImports 解析单个文件的全部 import（含解析失败信息）
func parseImports(t *testing.T, path string) ([]importSpec, []violation) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, []violation{{file: path, msg: "解析失败: " + err.Error()}}
	}
	specs := make([]importSpec, 0, len(f.Imports))
	for _, spec := range f.Imports {
		specs = append(specs, importSpec{
			path: unquote(spec.Path.Value),
			line: fset.Position(spec.Pos()).Line,
		})
	}
	return specs, nil
}

func unquote(s string) string { return strings.Trim(s, `"`) }

// isExternal 判断 import 是否为第三方依赖（stdlib 的首段不含点，如 fmt、net/http）
func isExternal(importPath string) bool {
	first := importPath
	if i := strings.IndexByte(importPath, '/'); i >= 0 {
		first = importPath[:i]
	}
	return strings.Contains(first, ".")
}

// listModuleRoots 返回 internal/* 与 example/* 下的业务模块目录（跳过 `_` 前缀）
func listModuleRoots(t *testing.T, tops ...string) []string {
	t.Helper()
	var roots []string
	for _, top := range tops {
		entries, err := os.ReadDir(top)
		if err != nil {
			t.Fatalf("读取目录失败 %s: %v", top, err)
		}
		for _, e := range entries {
			if e.IsDir() && !strings.HasPrefix(e.Name(), "_") {
				roots = append(roots, filepath.Join(top, e.Name()))
			}
		}
	}
	return roots
}

func reportViolations(t *testing.T, rule string, vs []violation) {
	t.Helper()
	if len(vs) == 0 {
		return
	}
	var b strings.Builder
	b.WriteString("架构守卫 [")
	b.WriteString(rule)
	b.WriteString("] 命中违规：\n")
	for _, v := range vs {
		b.WriteString("  - ")
		b.WriteString(v.String())
		b.WriteString("\n")
	}
	b.WriteString("规则见 .agent/rules/ddd-architecture.md；修改红线需同步更新 tests/architecture/")
	t.Fatal(b.String())
}
