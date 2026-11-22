// Command reconcile 对账：拉取近期订单，逐笔向支付渠道查单，输出差异报告。
//
// 用法（在 server 目录执行，数据库沿用 manifest/config/config.yaml）：
//
//	go run ./hack/reconcile -hours 24
//	go run ./hack/reconcile -hours 72 -tenant 2 -channel wechat -fix
//
// -fix 只处理“渠道已支付、本地仍待支付”的订单，调用与回调一致的幂等结算；
// 其余差异（本地已支付但渠道未支付、金额不符）只报告，等待人工处理。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"recruit/server/internal/model"
	"recruit/server/internal/modules/order"
	"recruit/server/internal/payment"
	tenantstore "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

const dbLayout = "2006-01-02 15:04:05"

func main() {
	hours := flag.Int("hours", 24, "回看小时数")
	tenantID := flag.Int64("tenant", 0, "只对账指定租户，0 表示全部")
	channel := flag.String("channel", "", "只对账指定渠道前缀，如 wechat / alipay")
	limit := flag.Int("limit", 500, "单次最多处理订单数")
	fix := flag.Bool("fix", false, "自动结算渠道已支付但本地待支付的订单")
	flag.Parse()

	ctx := context.Background()
	registry := payment.NewRegistry()
	service := order.NewServiceWithRegistry(registry)

	fmt.Printf("mode=%s hours=%d tenant=%d channel=%s fix=%v\n", registry.Mode(), *hours, *tenantID, *channel, *fix)

	since := time.Now().UTC().Add(-time.Duration(*hours) * time.Hour).Format(dbLayout)
	m := tenantstore.ModelWithoutScope(ctx, "payment_order").
		Where("status IN (?)", []string{"pending_payment", "paid"}).
		Where("created_at >= ?", since).
		OrderAsc("id").
		Limit(*limit)
	if *tenantID > 0 {
		m = m.Where("tenant_id", *tenantID)
	}
	var rows []model.PaymentOrder
	if err := m.Scan(&rows); err != nil {
		fmt.Fprintf(os.Stderr, "query orders: %v\n", err)
		os.Exit(2)
	}

	checked, mismatches, fixed, failures := 0, 0, 0, 0
	for _, row := range rows {
		payChannel := strings.TrimSpace(row.PayChannel)
		if payChannel == "" {
			payChannel = "wechat_native"
		}
		if *channel != "" && !strings.HasPrefix(payChannel, *channel) {
			continue
		}
		provider, err := registry.ForChannel(payChannel)
		if err != nil {
			failures++
			report("ERROR", row, "unsupported channel: "+err.Error())
			continue
		}
		result, err := provider.Query(ctx, payment.QueryRequest{
			OrderNo:       row.OrderNo,
			TransactionNo: row.TransactionNo,
			Channel:       payChannel,
			AmountCent:    row.PayableCent,
			LocalStatus:   row.Status,
		})
		checked++
		if err != nil {
			failures++
			report("ERROR", row, err.Error())
			continue
		}

		localPaid := row.Status == "paid"
		switch {
		case localPaid && !result.Paid:
			mismatches++
			report("MISMATCH", row, "本地已支付，渠道未支付")
		case !localPaid && result.Paid:
			if !*fix {
				mismatches++
				report("MISMATCH", row, "渠道已支付，本地未结算")
				continue
			}
			tenantCtx := tenantctx.With(ctx, tenantctx.Info{ID: row.TenantID, Status: "active"})
			transactionNo := result.TransactionNo
			if transactionNo == "" {
				transactionNo = row.TransactionNo
			}
			if err = service.SettleReconciled(tenantCtx, row.OrderNo, transactionNo, callbackChannel(payChannel)); err != nil {
				failures++
				report("FIX_FAILED", row, err.Error())
				continue
			}
			fixed++
			report("FIXED", row, "已按渠道结果补结算")
		case result.AmountCent > 0 && result.AmountCent != row.PayableCent:
			mismatches++
			report("MISMATCH", row, fmt.Sprintf("金额不一致 local=%d remote=%d", row.PayableCent, result.AmountCent))
		}
	}

	fmt.Printf("checked=%d mismatches=%d fixed=%d errors=%d\n", checked, mismatches, fixed, failures)
	if mismatches > 0 || failures > 0 {
		os.Exit(1)
	}
}

func report(status string, row model.PaymentOrder, detail string) {
	fmt.Printf("%s,%s,%d,%s,%s,%s\n", status, row.OrderNo, row.TenantID, row.PayChannel, row.Status, detail)
}

func callbackChannel(channel string) string {
	switch {
	case strings.HasPrefix(channel, "wechat"):
		return "wechat"
	case strings.HasPrefix(channel, "alipay"):
		return "alipay"
	default:
		return channel
	}
}
