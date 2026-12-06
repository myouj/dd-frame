package architecture

import (
	"testing"

	"github.com/example/dd-frame/app"
	applog "github.com/example/dd-frame/pkg/log"
)

// TestBuiltinProfilesValid 内置进程画像必须可解析且符合授权规则。
//
// 规则（AGENTS.md / module-conventions.md）：jwt+rbac 必须启用 auth 模块；
// 未在画像中启用的模块不得注册路由。修改 app/profile.go 或进程入口后本守卫兜底。
func TestBuiltinProfilesValid(t *testing.T) {
	// ResolveProfile 内部走全局日志，测试环境需先初始化，否则 nil panic
	applog.Init("error", "json")

	cfg := &app.Config{}
	for _, name := range []string{"server", "admin", "job"} {
		p, err := app.ResolveProfile(cfg, name)
		if err != nil {
			t.Fatalf("内置画像 %q 解析失败: %v", name, err)
		}
		if p.Name != name {
			t.Errorf("画像 %q 名称不一致: %q", name, p.Name)
		}
	}

	server, _ := app.ResolveProfile(cfg, "server")
	if server.AuthMode != app.AuthJWTAndRBAC {
		t.Errorf("server 应为 jwt+rbac，实际 %q", server.AuthMode)
	}
	if !server.HasModule("auth") || !server.HasModule("order") {
		t.Errorf("server 应启用 auth 与 order，实际 %v", server.Modules)
	}

	admin, _ := app.ResolveProfile(cfg, "admin")
	if admin.AuthMode != app.AuthJWTAndRBAC {
		t.Errorf("admin 应为 jwt+rbac，实际 %q", admin.AuthMode)
	}
	if !admin.HasModule("auth") {
		t.Errorf("admin 必须启用 auth，实际 %v", admin.Modules)
	}

	job, _ := app.ResolveProfile(cfg, "job")
	if job.AuthMode != app.AuthNone {
		t.Errorf("job 应为 none，实际 %q", job.AuthMode)
	}
}

// TestProfileOverrideRejectsRBACWithoutAuth 配置覆盖绕过校验必须被拒绝。
//
// 这是校验规则自身的回归测试：jwt+rbac 但未启用 auth 的画像必须报错。
func TestProfileOverrideRejectsRBACWithoutAuth(t *testing.T) {
	applog.Init("error", "json")

	cfg := &app.Config{
		Profiles: map[string]app.ProfileOverride{
			"admin": {Modules: []string{"order"}}, // 保持 jwt+rbac 但去掉 auth
		},
	}
	if _, err := app.ResolveProfile(cfg, "admin"); err == nil {
		t.Fatal("jwt+rbac 未启用 auth 的画像应解析失败，实际通过")
	}

	// 未知模块同样必须拒绝
	cfg = &app.Config{
		Profiles: map[string]app.ProfileOverride{
			"server": {Modules: []string{"auth", "payment"}},
		},
	}
	if _, err := app.ResolveProfile(cfg, "server"); err == nil {
		t.Fatal("包含未注册模块的画像应解析失败，实际通过")
	}
}
