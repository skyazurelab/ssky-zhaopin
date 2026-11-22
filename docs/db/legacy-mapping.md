# 旧库 → 新库映射

> 由 `tools/db/gen_schema.py` 生成。旧库指 `buildadmin-recruit` 的 `database/`（含 `patches/`）。
> 表名去掉 `lshd_zhaopinhign_` 前缀后基本保持 1:1，便于 binlog 增量与回滚。

## 1. 表级映射

| 新表 | 旧表 | 说明 |
| --- | --- | --- |
| `admin_user` | `lshd_zhaopinhign_admin_user` | 列改名对齐契约（见下） |
| `admin_role` | `lshd_zhaopinhign_admin_role` | 原样迁移 + tenant_id |
| `admin_menu` | `lshd_zhaopinhign_admin_menu` | 原样迁移 + tenant_id |
| `user` | `lshd_zhaopinhign_user` | 原样迁移 + tenant_id |
| `industry` | `lshd_zhaopinhign_industry` | 原样迁移 + tenant_id |
| `job_category` | `lshd_zhaopinhign_job_category` | 原样迁移 + tenant_id |
| `company` | `lshd_zhaopinhign_company` | 合并状态列（见下） |
| `company_user` | `lshd_zhaopinhign_company_user` | 原样迁移 + tenant_id |
| `company_auth` | `lshd_zhaopinhign_company_auth` | 原样迁移 + tenant_id |
| `company_image` | `lshd_zhaopinhign_company_image` | 列改名对齐契约（见下） |
| `job` | `lshd_zhaopinhign_job` | 合并状态列（见下） |
| `job_audit_log` | `lshd_zhaopinhign_job_audit_log` | 原样迁移 + tenant_id |
| `resume` | `lshd_zhaopinhign_resume` | 列改名对齐契约（见下） |
| `resume_education` | `lshd_zhaopinhign_resume_education` | 列改名对齐契约（见下） |
| `resume_work` | `lshd_zhaopinhign_resume_work` | 列改名对齐契约（见下） |
| `resume_project` | `lshd_zhaopinhign_resume_project` | 列改名对齐契约（见下） |
| `resume_attachment` | `lshd_zhaopinhign_resume_attachment` | 列改名对齐契约（见下） |
| `job_apply` | `lshd_zhaopinhign_job_apply` | 列改名对齐契约（见下） |
| `job_apply_log` | `lshd_zhaopinhign_job_apply_log` | 原样迁移 + tenant_id |
| `interview` | `lshd_zhaopinhign_interview` | 列改名对齐契约（见下） |
| `banner` | `lshd_zhaopinhign_banner` | 列改名对齐契约（见下） |
| `notice` | `lshd_zhaopinhign_notice` | 列改名对齐契约（见下） |
| `agreement` | `lshd_zhaopinhign_agreement` | 列改名对齐契约（见下） |
| `user_notice` | `lshd_zhaopinhign_user_notice` | 原样迁移 + tenant_id |
| `favorite` | `lshd_zhaopinhign_favorite` | 原样迁移 + tenant_id |
| `browse_history` | `lshd_zhaopinhign_browse_history` | 原样迁移 + tenant_id |
| `report` | `lshd_zhaopinhign_report` | 列改名对齐契约（见下） |
| `payment_order` | `lshd_zhaopinhign_payment_order` | 原样迁移 + tenant_id |
| `package` | `lshd_zhaopinhign_package` | 原样迁移 + tenant_id |
| `company_package_order` | `lshd_zhaopinhign_company_package_order` | 原样迁移 + tenant_id |
| `distribution_relation` | `lshd_zhaopinhign_distribution_relation` | 原样迁移 + tenant_id |
| `distribution_record` | `lshd_zhaopinhign_distribution_record` | 原样迁移 + tenant_id |
| `job_top_order` | `lshd_zhaopinhign_job_top_order` | 原样迁移 + tenant_id |
| `job_fair` | `lshd_zhaopinhign_job_fair` | 列改名对齐契约（见下） |
| `live_room` | `lshd_zhaopinhign_live_room` | 列改名对齐契约（见下） |
| `red_packet` | `lshd_zhaopinhign_red_packet` | 列改名对齐契约（见下） |
| `red_packet_claim` | `lshd_zhaopinhign_red_packet_claim` | 原样迁移 + tenant_id |
| `admin_operation_log` | `lshd_zhaopinhign_admin_operation_log` | 原样迁移 + tenant_id |
| `signup_export_log` | `lshd_zhaopinhign_signup_export_log` | 原样迁移 + tenant_id |
| `event_signup` | `lshd_zhaopinhign_event_signup` | 列改名对齐契约（见下） |
| `chat_conversation` | `lshd_zhaopinhign_chat_conversation` | 原样迁移 + tenant_id |
| `chat_message` | `lshd_zhaopinhign_chat_message` | 原样迁移 + tenant_id |
| `feedback` | `lshd_zhaopinhign_feedback` | 原样迁移 + tenant_id |
| `article` | `lshd_zhaopinhign_article` | 列改名对齐契约（见下） |
| `invoice_request` | `lshd_zhaopinhign_invoice_request` | 原样迁移 + tenant_id |
| `company_resume_view` | `lshd_zhaopinhign_company_resume_view` | 原样迁移 + tenant_id |
| `setting` | `lshd_zhaopinhign_setting` | 原样迁移 + tenant_id |
| `dict_item` | `lshd_zhaopinhign_dict_item` | 原样迁移 + tenant_id |
| `sensitive_word` | `lshd_zhaopinhign_sensitive_word` | 列改名对齐契约（见下） |
| `moderation_log` | `lshd_zhaopinhign_moderation_log` | 原样迁移 + tenant_id |
| `file` | — | 新增：上传文件元数据（新增） |
| `notification_template` | — | 新增：通知模板（新增） |
| `region` | — | 新增：行政区划（全局） |
| `payment_refund` | — | 新增：退款单（新增） |
| `tenant` | — | 新增：租户主表 |
| `tenant_domain` | — | 新增：租户域名 |
| `tenant_config` | — | 新增：租户配置（键值） |
| `tenant_quota` | — | 新增：租户资源配额 |
| `tenant_subscription` | — | 新增：租户订阅周期 |
| `tenant_wechat` | — | 新增：租户微信配置 |
| `platform_impersonation_log` | — | 新增：平台代操作审计（append-only） |
| `tenant_operation_log` | — | 新增：租户侧操作审计（含平台代操作标记） |

## 2. 列级变化

只列出需要改写的列；未列出的列按原样迁移。

### admin_user

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `nickname` | `name` | 改名为与契约一致 |

### admin_role

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |

### admin_menu

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |

### user

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `gender` | `gender` | tinyint → varchar(20) |
| `status` | `status` | tinyint → varchar(20) |

### industry

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |

### job_category

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |

### company

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `audit_status` | `-` | 合并进 status |
| `status` | `-` | 合并进 status |

### company_user

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |

### company_auth

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `audit_status` | `status` | 改名并枚举化 |

### company_image

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `image_url` | `url` | 改名为与契约一致 |

### job

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `employment_type` | `employment_type` | tinyint → varchar(20) |
| `experience_level` | `experience_level` | tinyint → varchar(20) |
| `education_level` | `education_level` | tinyint → varchar(20) |
| `salary_min` | `salary_min_cent` | decimal → bigint，×100 存分 |
| `salary_max` | `salary_max_cent` | decimal → bigint，×100 存分 |
| `audit_status` | `-` | 合并进 status |
| `publish_status` | `-` | 合并进 status |
| `refresh_at` | `refreshed_at` | 改名为与契约一致 |

### job_audit_log

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `audit_status` | `status` | 改名并枚举化 |

### resume

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `gender` | `gender` | tinyint → varchar(20) |
| `education_level` | `education_level` | tinyint → varchar(20) |
| `job_status` | `job_status` | tinyint → varchar(20) |
| `expect_salary_min` | `expect_salary_min_cent` | decimal → bigint，×100 存分 |
| `expect_salary_max` | `expect_salary_max_cent` | decimal → bigint，×100 存分 |
| `status` | `status` | tinyint → varchar(20) |
| `realname` | `name` | 改名为与契约一致 |

### resume_education

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `education_level` | `education_level` | tinyint → varchar(20) |
| `school_name` | `school` | 改名为与契约一致 |
| `education_level` | `degree` | 改名为与契约一致 |
| `start_date` | `start_on` | 改名为与契约一致 |
| `end_date` | `end_on` | 改名为与契约一致 |

### resume_work

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `position_name` | `position` | 改名为与契约一致 |
| `start_date` | `start_on` | 改名为与契约一致 |
| `end_date` | `end_on` | 改名为与契约一致 |

### resume_project

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `project_name` | `name` | 改名为与契约一致 |
| `role_name` | `role` | 改名为与契约一致 |
| `start_date` | `start_on` | 改名为与契约一致 |
| `end_date` | `end_on` | 改名为与契约一致 |

### resume_attachment

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `file_url` | `url` | 改名为与契约一致 |
| `file_name` | `name` | 改名为与契约一致 |
| `file_size` | `size` | 改名为与契约一致 |

### job_apply

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `apply_status` | `status` | 改名并枚举化 |
| `apply_source` | `source` | 改名为与契约一致 |

### job_apply_log

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `from_status` | `from_status` | tinyint → varchar(20) |
| `to_status` | `to_status` | tinyint → varchar(20) |

### interview

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `interview_type` | `type` | 改名并枚举化 |
| `interview_status` | `status` | 改名并枚举化 |
| `interview_round` | `round` | 改名为与契约一致 |
| `address` | `location` | 改名为与契约一致 |

### banner

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `target_client` | `client` | 改名为与契约一致 |

### notice

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `publish_at` | `published_at` | 改名为与契约一致 |

### agreement

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `type` | `code` | 改名为与契约一致 |

### report

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `handle_status` | `status` | 改名并枚举化 |
| `content` | `description` | 改名为与契约一致 |

### payment_order

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `amount` | `amount_cent` | decimal → bigint，×100 存分 |
| `pay_status` | `status` | 改名并枚举化 |

### package

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `price` | `price_cent` | decimal → bigint，×100 存分 |
| `status` | `status` | tinyint → varchar(20) |

### company_package_order

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `order_status` | `status` | 改名并枚举化 |

### distribution_relation

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |

### distribution_record

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `order_amount` | `order_amount_cent` | decimal → bigint，×100 存分 |
| `commission_amount` | `commission_amount_cent` | decimal → bigint，×100 存分 |
| `commission_status` | `status` | 改名并枚举化 |

### job_top_order

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `unit_price` | `unit_price_cent` | decimal → bigint，×100 存分 |
| `amount` | `amount_cent` | decimal → bigint，×100 存分 |
| `order_status` | `status` | 改名并枚举化 |

### job_fair

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `address` | `venue` | 改名为与契约一致 |

### live_room

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `live_status` | `live_status` | tinyint → varchar(20) |
| `cover_image` | `cover_url` | 改名为与契约一致 |

### red_packet

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `total_amount` | `total_amount_cent` | decimal → bigint，×100 存分 |
| `claimed_amount` | `claimed_amount_cent` | decimal → bigint，×100 存分 |
| `min_amount` | `min_amount_cent` | decimal → bigint，×100 存分 |
| `max_amount` | `max_amount_cent` | decimal → bigint，×100 存分 |
| `status` | `status` | tinyint → varchar(20) |
| `total_amount_cent` | `amount_total_cent` | 改名为与契约一致 |
| `claimed_quantity` | `claim_count` | 改名为与契约一致 |
| `min_amount_cent` | `per_user_min_cent` | 改名为与契约一致 |
| `max_amount_cent` | `per_user_max_cent` | 改名为与契约一致 |

### red_packet_claim

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `claim_amount` | `claim_amount_cent` | decimal → bigint，×100 存分 |
| `claim_status` | `status` | 改名并枚举化 |

### admin_operation_log

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `result` | 改名并枚举化 |

### event_signup

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `mobile` | `phone` | 改名为与契约一致 |

### chat_conversation

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |

### feedback

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |

### article

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |
| `cover` | `cover_url` | 改名为与契约一致 |

### invoice_request

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `amount` | `amount_cent` | decimal → bigint，×100 存分 |
| `title_type` | `type` | 改名并枚举化 |
| `status` | `status` | tinyint → varchar(20) |

### dict_item

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `status` | `status` | tinyint → varchar(20) |

### sensitive_word

| 旧列 | 新列 | 变化 |
| --- | --- | --- |
| `level` | `level` | tinyint → varchar(20) |
| `word` | `keyword` | 改名为与契约一致 |
| `status` | `enabled` | 改名为与契约一致 |

## 3. 状态码映射

旧库存 `tinyint` 码，新库统一为契约里的字符串枚举。迁移脚本按此表 `CASE` 转换。

- **admin_menu.status → status**：`0` → `disabled`、`1` → `enabled`
- **admin_role.status → status**：`0` → `disabled`、`1` → `enabled`
- **admin_user.status → status**：`0` → `disabled`、`1` → `active`
- **user.status → status**：`0` → `disabled`、`1` → `active`
- **company_user.status → status**：`0` → `disabled`、`1` → `active`
- **company_image.status → status**：`0` → `disabled`、`1` → `enabled`
- **industry.status → status**：`0` → `disabled`、`1` → `enabled`
- **job_category.status → status**：`0` → `disabled`、`1` → `enabled`
- **package.status → status**：`0` → `disabled`、`1` → `enabled`
- **banner.status → status**：`0` → `disabled`、`1` → `enabled`
- **dict_item.status → status**：`0` → `disabled`、`1` → `enabled`
- **agreement.status → status**：`0` → `draft`、`1` → `published`
- **article.status → status**：`0` → `draft`、`1` → `published`、`2` → `offline`
- **notice.status → status**：`0` → `draft`、`1` → `published`
- **job_fair.status → status**：`0` → `draft`、`1` → `published`
- **chat_conversation.status → status**：`0` → `closed`、`1` → `active`
- **company_auth.audit_status → status**：`0` → `pending_review`、`1` → `approved`、`2` → `rejected`
- **job_audit_log.audit_status → status**：`1` → `approved`、`2` → `rejected`
- **job_apply.apply_status → status**：`10` → `submitted`、`20` → `viewed`、`30` → `communicating`、`40` → `interviewing`、`50` → `offered`、`60` → `rejected`、`70` → `withdrawn`
- **interview.interview_status → status**：`10` → `pending`、`20` → `confirmed`、`30` → `completed`、`40` → `cancelled`、`50` → `no_show`
- **live_room.live_status → live_status**：`10` → `scheduled`、`20` → `live`、`30` → `ended`
- **live_room.status → status**：`0` → `disabled`、`1` → `enabled`
- **red_packet.status → status**：`0` → `disabled`、`1` → `active`
- **red_packet_claim.claim_status → status**：`10` → `pending`、`20` → `claimed`、`30` → `closed`
- **event_signup.status → status**：`10` → `pending`、`20` → `confirmed`、`30` → `cancelled`、`40` → `rejected`
- **feedback.status → status**：`0` → `pending`、`1` → `resolved`
- **report.handle_status → status**：`10` → `pending`、`20` → `upheld`、`30` → `closed`
- **payment_order.pay_status → status**：`10` → `pending_payment`、`20` → `paid`、`30` → `cancelled`、`40` → `refunded`
- **company_package_order.order_status → status**：`10` → `pending_payment`、`20` → `active`、`30` → `expired`、`40` → `closed`
- **job_top_order.order_status → status**：`10` → `pending_payment`、`20` → `active`、`30` → `expired`、`40` → `closed`
- **distribution_record.commission_status → status**：`10` → `pending`、`20` → `settled`、`30` → `cancelled`
- **invoice_request.status → status**：`0` → `pending`、`1` → `issued`、`2` → `rejected`
- **admin_operation_log.status → result**：`0` → `success`、`1` → `failed`
- **resume.status → status**：`0` → `blocked`、`1` → `active`
- **resume.job_status → job_status**：`10` → `looking`、`20` → `open`、`30` → `not_looking`
- **sensitive_word.level → level**：`1` → `review`、`2` → `block`
- **interview.interview_type → type**：`1` → `onsite`、`2` → `video`、`3` → `phone`
- **invoice_request.title_type → type**：`1` → `company`、`2` → `personal`
- **resume_attachment.status → status**：`0` → `disabled`、`1` → `enabled`
- **distribution_relation.status → status**：`0` → `disabled`、`1` → `enabled`
- **job.employment_type → employment_type**：`1` → `full_time`、`2` → `part_time`、`3` → `internship`
- **sensitive_word.enabled**：旧 `1`/`0` 直接转为布尔列（默认 1），与契约同名

**job.status**（合并列）：

| 旧条件 | 新值 | 含义 |
| --- | --- | --- |
| publish_status=10 | `draft` | 草稿 |
| audit_status=0 AND publish_status=20 | `pending_review` | 待审核 |
| audit_status=1 AND publish_status=20 | `published` | 已发布 |
| audit_status=2 | `rejected` | 审核驳回 |
| publish_status=30 | `offline` | 已下线 |
| publish_status=40 | `closed` | 已招满 |
| expires_at < NOW() | `expired` | 到期（定时任务推进） |

**company.status**（合并列）：

| 旧条件 | 新值 | 含义 |
| --- | --- | --- |
| audit_status=0 | `pending_review` | 待审核 |
| audit_status=1 AND status=1 | `active` | 已通过并启用 |
| audit_status=2 | `rejected` | 审核驳回 |
| status=0 | `disabled` | 平台停用 |


### 需人工核对的字典映射

旧库这几列的码值没有写进字段注释，下表是按常见约定推断的，**迁移前必须**先用 `SELECT <列>, COUNT(*) FROM <表> GROUP BY 1;` 核对分布再转换。

- **job.experience_level**：`0` → `none`、`1` → `under_1`、`2` → `one_to_3`、`3` → `three_to_5`、`4` → `five_to_10`、`5` → `over_10`
- **job.education_level**：`0` → `none`、`1` → `high_school`、`2` → `associate`、`3` → `bachelor`、`4` → `master`、`5` → `doctor`
- **resume.education_level**：`0` → `none`、`1` → `high_school`、`2` → `associate`、`3` → `bachelor`、`4` → `master`、`5` → `doctor`
- **resume_education.education_level**：`0` → `none`、`1` → `high_school`、`2` → `associate`、`3` → `bachelor`、`4` → `master`、`5` → `doctor`
- **resume.gender**：`0` → `undisclosed`、`1` → `male`、`2` → `female`
- **user.gender**：`0` → `undisclosed`、`1` → `male`、`2` → `female`

## 4. 迁移脚本要点

```sql
-- 1) 存量全部归属默认租户
UPDATE {table} SET tenant_id = 1;

-- 2) 金额转分（逐列显式列出，不用通配）
UPDATE job SET salary_min_cent = ROUND(salary_min * 100), salary_max_cent = ROUND(salary_max * 100);

-- 3) 状态码转字符串（以投递为例）
UPDATE job_apply SET status = CASE apply_status
  WHEN 10 THEN 'submitted' WHEN 20 THEN 'viewed' WHEN 30 THEN 'communicating'
  WHEN 40 THEN 'interviewing' WHEN 50 THEN 'offered' WHEN 60 THEN 'rejected'
  WHEN 70 THEN 'withdrawn' END;

-- 4) 职位 / 企业状态合并
UPDATE job SET status = CASE
  WHEN publish_status = 10 THEN 'draft'
  WHEN audit_status = 2 THEN 'rejected'
  WHEN publish_status = 30 THEN 'offline'
  WHEN publish_status = 40 THEN 'closed'
  WHEN audit_status = 0 THEN 'pending_review'
  ELSE 'published' END;
```

- 唯一键改造前先查重：`SELECT tenant_id, mobile, COUNT(*) FROM user GROUP BY 1,2 HAVING COUNT(*)>1;`
- 金额列改名后旧列不要立刻删，灰度期保留只读，切流稳定后再 `DROP COLUMN`。
- 状态列转换与业务上线解耦：先加新列 → 双写 → 回填 → 切换读 → 删旧列。
