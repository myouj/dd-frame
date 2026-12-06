package app

import (
	"fmt"

	applog "github.com/example/dd-frame/pkg/log"
)

// AuthMode 进程使用的授权模式
//
// 每个进程入口通过 Profile 声明自己的授权模式，组合根据此装配中间件。
type AuthMode string

const (
	// AuthNone 不挂载任何认证中间件，适合内部进程或任务进程
	AuthNone AuthMode = "none"
	// AuthJWT 仅挂载 JWT 认证
	AuthJWT AuthMode = "jwt"
	// AuthJWTAndRBAC 挂载 JWT + RBAC 权限校验
	AuthJWTAndRBAC AuthMode = "jwt+rbac"
)

// ProcessProfile 进程画像
//
// 描述一个进程入口需要哪些基础设施、哪种授权模式、哪些业务模块。
// 这是「多进程 + 按进程选择授权/API」的核心数据结构。
type ProcessProfile struct {
	Name          string   // 进程名，用于日志与配置覆盖
	AuthMode      AuthMode // 授权模式
	NeedDB        bool     // 是否需要数据库连接
	NeedRedis     bool     // 是否需要 Redis 连接
	Modules       []string // 启用的业务模块名（空表示不注册任何业务路由）
	EnableSwagger bool     // 是否挂载 Swagger UI

	HTTPPort int // HTTP 监听端口，<=0 表示使用全局配置
}

// 预置进程画像。可通过 config.yaml 的 profiles 段覆盖同名字段。
var builtinProfiles = map[string]ProcessProfile{
	"server": {
		Name:          "server",
		AuthMode:      AuthJWTAndRBAC,
		NeedDB:        true,
		NeedRedis:     true,
		Modules:       []string{"auth", "order"},
		EnableSwagger: true,
	},
	"admin": {
		Name:          "admin",
		AuthMode:      AuthJWTAndRBAC,
		NeedDB:        true,
		NeedRedis:     false,
		Modules:       []string{"auth"},
		EnableSwagger: true,
	},
	"job": {
		Name:          "job",
		AuthMode:      AuthNone,
		NeedDB:        true,
		NeedRedis:     false,
		Modules:       nil,
		EnableSwagger: false,
	},
}

// ProfileOverride 配置文件中对进程画像的覆盖项
//
// 指针字段用于区分「未配置」与「显式配置为 false/0」。
type ProfileOverride struct {
	AuthMode      *AuthMode `mapstructure:"auth_mode"`
	NeedDB        *bool     `mapstructure:"need_db"`
	NeedRedis     *bool     `mapstructure:"need_redis"`
	Modules       []string  `mapstructure:"modules"`
	EnableSwagger *bool     `mapstructure:"swagger"`
	HTTPPort      *int      `mapstructure:"http_port"`
}

// ResolveProfile 解析进程画像：内置默认值 + 配置覆盖 + 校验
func ResolveProfile(cfg *Config, name string) (ProcessProfile, error) {
	base, ok := builtinProfiles[name]
	if !ok {
		return ProcessProfile{}, fmt.Errorf("unknown process profile %q", name)
	}

	if override, exists := cfg.Profiles[name]; exists {
		if override.AuthMode != nil {
			base.AuthMode = *override.AuthMode
		}
		if override.NeedDB != nil {
			base.NeedDB = *override.NeedDB
		}
		if override.NeedRedis != nil {
			base.NeedRedis = *override.NeedRedis
		}
		if override.Modules != nil {
			base.Modules = override.Modules
		}
		if override.EnableSwagger != nil {
			base.EnableSwagger = *override.EnableSwagger
		}
		if override.HTTPPort != nil {
			base.HTTPPort = *override.HTTPPort
		}
	}

	if err := validateProfile(base); err != nil {
		return ProcessProfile{}, fmt.Errorf("invalid profile %q: %w", name, err)
	}

	applog.Info("process profile resolved",
		"process", base.Name,
		"auth", string(base.AuthMode),
		"modules", fmt.Sprintf("%v", base.Modules),
	)
	return base, nil
}

func validateProfile(p ProcessProfile) error {
	switch p.AuthMode {
	case AuthNone, AuthJWT, AuthJWTAndRBAC:
	default:
		return fmt.Errorf("unsupported auth mode %q", p.AuthMode)
	}
	seen := make(map[string]struct{}, len(p.Modules))
	for _, m := range p.Modules {
		if _, ok := registeredModules[m]; !ok {
			return fmt.Errorf("unknown module %q", m)
		}
		if _, dup := seen[m]; dup {
			return fmt.Errorf("duplicate module %q", m)
		}
		seen[m] = struct{}{}
	}
	// RBAC 需要 auth 模块提供 PermissionChecker
	if p.AuthMode == AuthJWTAndRBAC {
		if _, ok := seen["auth"]; !ok {
			return fmt.Errorf("auth mode jwt+rbac requires the auth module to be enabled")
		}
	}
	return nil
}

// HasModule 判断画像是否启用了指定模块
func (p ProcessProfile) HasModule(name string) bool {
	for _, m := range p.Modules {
		if m == name {
			return true
		}
	}
	return false
}
