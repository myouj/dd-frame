package main

import (
	"flag"
	"fmt"
	"os"

	"gorm.io/gorm"

	"github.com/example/dd-frame/app"
	authmodule "github.com/example/dd-frame/internal/auth"
	"github.com/example/dd-frame/pkg/auth"
	applog "github.com/example/dd-frame/pkg/log"
)

func main() {
	configPath := flag.String("config", "config/config.yaml", "配置文件路径")
	action := flag.String("action", "up", "迁移动作：up / down / status / steps")
	steps := flag.Int("steps", 1, "steps 动作执行的步数（负数表示回滚）")
	seed := flag.Bool("seed", false, "迁移后初始化种子数据（admin 角色/用户 + 基础权限）")
	flag.Parse()

	// 1. 加载配置 + 日志
	cfg, err := app.LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %s\n", err)
		os.Exit(1)
	}
	app.InitLogger(&cfg.Log)
	defer applog.Sync()

	// 2. 连接数据库
	db, err := app.InitDatabase(&cfg.Database)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect database failed: %s\n", err)
		os.Exit(1)
	}
	if db == nil {
		fmt.Fprintln(os.Stderr, "database not configured, nothing to do")
		os.Exit(1)
	}
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	// 3. 执行迁移动作
	switch *action {
	case "up":
		fmt.Println("==> migrating up...")
		if err := app.MigrateUp(db); err != nil {
			fmt.Fprintf(os.Stderr, "migrate up failed: %s\n", err)
			os.Exit(1)
		}
		fmt.Println("==> migrate up done")
	case "down":
		fmt.Println("==> migrating down (all)...")
		if err := app.MigrateDown(db); err != nil {
			fmt.Fprintf(os.Stderr, "migrate down failed: %s\n", err)
			os.Exit(1)
		}
		fmt.Println("==> migrate down done")
	case "steps":
		fmt.Printf("==> migrating %d step(s)...\n", *steps)
		if err := app.MigrateSteps(db, *steps); err != nil {
			fmt.Fprintf(os.Stderr, "migrate steps failed: %s\n", err)
			os.Exit(1)
		}
		fmt.Println("==> migrate steps done")
	case "status":
		version, dirty, err := app.MigrateVersion(db)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read migration version failed: %s\n", err)
			os.Exit(1)
		}
		fmt.Printf("==> current version: %d, dirty: %v\n", version, dirty)
	default:
		fmt.Fprintf(os.Stderr, "unknown action %q (want up/down/status/steps)\n", *action)
		os.Exit(1)
	}

	// 4. 种子数据（可选）
	if *seed {
		fmt.Println("==> seeding data...")
		seedData(db, cfg)
		fmt.Println("==> seed data initialized")
	}

	fmt.Println("done.")
}

// seedData 通过 auth 模块的 Wire 触发种子数据（幂等）。
// 表结构由前面的 MigrateUp 负责，Wire 此处只写数据。
func seedData(db *gorm.DB, cfg *app.Config) {
	jwtMgr := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpiresIn)
	authmodule.Wire(db, jwtMgr, true)
}
