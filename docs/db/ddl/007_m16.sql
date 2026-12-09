-- M16 增量：平台账号 TOTP 二次验证
-- 说明：
--   1. 平台运营账号仍存放在 admin_user（tenant_id = 0），不新增表；
--   2. totp_secret 为空表示未绑定，totp_enabled = 1 且密钥非空时登录必须校验；
--   3. totp_last_step 记录最近一次通过的时间步，用条件更新拒绝同周期重放。

ALTER TABLE `admin_user`
  ADD COLUMN `totp_secret` varchar(64) NOT NULL DEFAULT '' COMMENT 'TOTP 密钥（Base32）',
  ADD COLUMN `totp_enabled` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否启用二次验证',
  ADD COLUMN `totp_last_step` bigint NOT NULL DEFAULT 0 COMMENT '最近一次通过的 TOTP 时间步';
