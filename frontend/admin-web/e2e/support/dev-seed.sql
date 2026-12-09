-- E2E 前置数据（仅用于本地 dev 库，勿在生产执行）
-- 目的：让「订单详情」「退款弹窗」用例有可断言的数据；用例只打开弹窗后取消，不会真正退款。
-- 执行：mysql -h127.0.0.1 -P13306 -urecruit -p recruit < e2e/support/dev-seed.sql

INSERT IGNORE INTO payment_order
  (tenant_id, order_no, buyer_type, buyer_id, biz_type, biz_id, amount_cent, status, paid_at,
   pay_channel, pay_method, discount_cent, payable_cent, paid_cent, title, company_user_id)
VALUES
  (1, 'E2E-DEV-0001', 'company', 101, 'package', 0, 9900, 'paid', NOW(),
   'wechat', 'native', 0, 9900, 9900, 'E2E 订单（dev 数据）', 0);

INSERT INTO invoice_request
  (tenant_id, company_id, payment_order_id, order_no, biz_type, amount_cent, type, title, tax_no, email, status, remark)
SELECT 1, 101, 0, 'E2E-DEV-0001', 'package', 9900, 'company', 'E2E 测试科技有限公司', '91310000E2E0000001', 'e2e@example.com', 'pending', 'E2E 前置数据'
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM invoice_request WHERE tenant_id = 1 AND order_no = 'E2E-DEV-0001');
