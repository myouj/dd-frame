package architecture

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var migrationName = regexp.MustCompile(`^(\d{6})_[a-z0-9_]+\.(up|down)\.sql$`)

// TestMigrationsPairAndNaming 迁移必须版本化且 up/down 成对。
//
// 规则（database-conventions.md / AGENTS.md）：数据库变更走 migrations/ 下的
// golang-migrate 版本化迁移，禁止 AutoMigrate 替代；每份 up 必须提供可回滚的 down。
func TestMigrationsPairAndNaming(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "migrations")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读取迁移目录失败: %v", err)
	}

	type pair struct{ up, down bool }
	seqs := map[string]*pair{}
	var order []string

	for _, e := range entries {
		name := e.Name()
		if name == "embed.go" {
			continue
		}
		m := migrationName.FindStringSubmatch(name)
		if m == nil {
			violations := []violation{{
				file: filepath.Join(dir, name),
				msg:  "迁移文件命名必须为 NNNNNN_小写下划线.up/down.sql（六位序号）",
			}}
			reportViolations(t, "迁移命名", violations)
			continue
		}
		seq, kind := m[1], m[2]
		if _, ok := seqs[seq]; !ok {
			seqs[seq] = &pair{}
			order = append(order, seq)
		}
		if kind == "up" {
			seqs[seq].up = true
		} else {
			seqs[seq].down = true
		}
	}

	var violations []violation
	sort.Strings(order)
	for _, seq := range order {
		p := seqs[seq]
		if !p.up || !p.down {
			violations = append(violations, violation{
				file: filepath.Join(dir, seq+"_"),
				msg:  "迁移 " + seq + " 的 up/down 不成对（up=" + boolLabel(p.up) + ", down=" + boolLabel(p.down) + "）",
			})
		}
	}
	reportViolations(t, "迁移成对", violations)
}

func boolLabel(b bool) string {
	if b {
		return "有"
	}
	return "缺"
}

// TestMigrationsEmbedded 确认 embed.go 仍嵌入迁移目录，防止迁移新增后忘记同步 embed。
func TestMigrationsEmbedded(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "migrations", "embed.go"))
	if err != nil {
		t.Fatalf("读取 migrations/embed.go 失败: %v", err)
	}
	src := string(data)
	if !strings.Contains(src, "go:embed") {
		t.Fatal("migrations/embed.go 缺少 go:embed 指令，迁移不会被编入二进制")
	}
	if !strings.Contains(src, "*.sql") {
		t.Fatal("migrations/embed.go 的 go:embed 未覆盖 *.sql，新增迁移可能不入包")
	}
}
