// Command admin-totp 管理平台账号（admin_user.tenant_id = 0）的 TOTP 二次验证。
//
// 用法（在 server/ 下）：
//
//	go run ./hack/admin-totp --username ops --status
//	go run ./hack/admin-totp --username ops --generate
//	go run ./hack/admin-totp --username ops --disable
//	go run ./hack/admin-totp --username ops --generate --dsn "mysql:..."
//
// --generate 会打印一次密钥与 otpauth:// 链接，录入验证器后请妥善销毁终端输出。
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/totp"
)

type platformAdmin struct {
	ID           int64      `orm:"id"`
	Username     string     `orm:"username"`
	TotpEnabled  int        `orm:"totp_enabled"`
	TotpLastStep int64      `orm:"totp_last_step"`
	LastLoginAt  *time.Time `orm:"last_login_at"`
}

type options struct {
	Username string
	Issuer   string
	Generate bool
	Disable  bool
}

func main() {
	username := flag.String("username", "", "平台账号用户名")
	dsn := flag.String("dsn", "", "数据库连接串，默认使用 manifest/config 的 database.default")
	issuer := flag.String("issuer", "招聘平台", "验证器里显示的发行方名称")
	generate := flag.Bool("generate", false, "生成新密钥并启用二次验证")
	disable := flag.Bool("disable", false, "停用二次验证并清空密钥")
	showStatus := flag.Bool("status", false, "查看绑定状态（默认动作）")
	flag.Parse()

	if *showStatus && (*generate || *disable) {
		fatal(fmt.Errorf("--status cannot be combined with --generate or --disable"))
	}

	ctx := context.Background()
	db, err := openDB(*dsn)
	if err != nil {
		fatal(err)
	}
	defer db.Close(ctx)

	opts := options{
		Username: *username,
		Issuer:   *issuer,
		Generate: *generate,
		Disable:  *disable,
	}
	if err = run(ctx, db, opts, os.Stdout); err != nil {
		fatal(err)
	}
}

func run(ctx context.Context, db gdb.DB, opts options, out io.Writer) error {
	name := strings.TrimSpace(opts.Username)
	if name == "" {
		return fmt.Errorf("--username is required")
	}
	if opts.Generate && opts.Disable {
		return fmt.Errorf("--generate and --disable are mutually exclusive")
	}

	var admin platformAdmin
	if err := db.Model("admin_user").Ctx(ctx).
		Where("tenant_id", 0).
		Where("username", name).
		Scan(&admin); err != nil {
		return fmt.Errorf("query platform admin %q: %w", name, err)
	}
	if admin.ID == 0 {
		return fmt.Errorf("platform admin %q not found (tenant_id=0)", name)
	}

	switch {
	case opts.Generate:
		secret, genErr := totp.GenerateSecret()
		if genErr != nil {
			return fmt.Errorf("generate secret: %w", genErr)
		}
		if _, err := db.Model("admin_user").Ctx(ctx).
			Where("tenant_id", 0).
			Where("id", admin.ID).
			Data(g.Map{
				"totp_secret":    secret,
				"totp_enabled":   1,
				"totp_last_step": 0,
				"updated_at":     time.Now(),
			}).Update(); err != nil {
			return fmt.Errorf("enable totp: %w", err)
		}
		fmt.Fprintf(out, "platform admin %s (id=%d): TOTP enabled\n", admin.Username, admin.ID)
		fmt.Fprintf(out, "secret: %s\n", secret)
		fmt.Fprintf(out, "otpauth: %s\n", totp.URI(opts.Issuer, admin.Username, secret))
		fmt.Fprintln(out, "密钥只显示这一次，请立即录入验证器；丢失后可用 --generate 重新绑定。")
	case opts.Disable:
		if _, err := db.Model("admin_user").Ctx(ctx).
			Where("tenant_id", 0).
			Where("id", admin.ID).
			Data(g.Map{
				"totp_secret":    "",
				"totp_enabled":   0,
				"totp_last_step": 0,
				"updated_at":     time.Now(),
			}).Update(); err != nil {
			return fmt.Errorf("disable totp: %w", err)
		}
		fmt.Fprintf(out, "platform admin %s (id=%d): TOTP disabled\n", admin.Username, admin.ID)
	default:
		state := "disabled"
		if admin.TotpEnabled == 1 {
			state = "enabled"
		}
		last := "-"
		if admin.LastLoginAt != nil {
			last = admin.LastLoginAt.Format(time.RFC3339)
		}
		fmt.Fprintf(out, "platform admin %s (id=%d): totp=%s last_step=%d last_login=%s\n",
			admin.Username, admin.ID, state, admin.TotpLastStep, last)
	}
	return nil
}

func openDB(dsn string) (gdb.DB, error) {
	if dsn == "" {
		return g.DB(), nil
	}
	node := gdb.ConfigNode{Link: dsn}
	switch {
	case strings.HasPrefix(dsn, "sqlite:"):
		node.Type = "sqlite"
	case strings.HasPrefix(dsn, "mysql:"):
		node.Type = "mysql"
	}
	return gdb.New(node)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "admin-totp:", err)
	os.Exit(1)
}
