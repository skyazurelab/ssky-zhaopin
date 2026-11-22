"""从旧库 DDL 生成旧表映射（schema.md 与可执行 DDL 已改由 gen_schema_from_ddl.py / docs/db/ddl 维护）。

旧库只作数据基线（字段名已经是 snake_case，可直接迁移），新库在此基础上：
- 租户表统一加 `tenant_id`，唯一键与索引一律以 `tenant_id` 打头；
- 金额 `decimal(10,2)` 一律改 `bigint` 存分，字段名加 `_cent`；
- 枚举型状态由 `tinyint` 改 `varchar(20)`，取值与 OpenAPI 契约一致；
- 新增 3 张契约需要但旧库没有的表：file / notification_template / payment_refund。

旧库路径可用 LEGACY_SQL_DIR 覆盖；生成物已入库，读文档不依赖旧库。
"""

from __future__ import annotations

import os
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LEGACY = Path(os.environ.get("LEGACY_SQL_DIR", r"D:\code\zhaopin-main\buildadmin-recruit\database"))
MD_OUT = ROOT / "docs" / "db" / "schema.md"
MAP_OUT = ROOT / "docs" / "db" / "legacy-mapping.md"
DDL_DIR = ROOT / "docs" / "db" / "ddl"
PREFIX = "lshd_zhaopinhign_"
GLOBAL = {"admin_menu", "industry", "job_category", "package", "region"}

TABLE_COMMENTS = {
    "admin_user": "租户后台管理员账号",
    "admin_role": "租户后台角色与权限",
    "admin_menu": "后台菜单模板（全局）",
    "admin_operation_log": "租户后台操作审计",
    "user": "C 端求职者账号",
    "industry": "行业字典（全局）",
    "job_category": "职位分类（全局）",
    "company": "企业主体",
    "company_user": "企业子账号",
    "company_auth": "企业资质认证",
    "company_image": "企业相册",
    "job": "职位",
    "job_audit_log": "职位审核记录",
    "resume": "简历主体",
    "resume_education": "教育经历",
    "resume_work": "工作经历",
    "resume_project": "项目经历",
    "resume_attachment": "简历附件",
    "job_apply": "投递记录",
    "job_apply_log": "投递状态流转日志",
    "interview": "面试邀约",
    "chat_conversation": "沟通会话",
    "chat_message": "会话消息",
    "favorite": "收藏",
    "browse_history": "浏览历史",
    "report": "投诉与举报",
    "payment_order": "支付订单",
    "payment_refund": "退款单（新增）",
    "package": "套餐模板（全局）",
    "company_package_order": "企业套餐订阅",
    "job_top_order": "职位置顶订单",
    "job_fair": "招聘会场次",
    "event_signup": "招聘会/直播报名",
    "live_room": "直播场次",
    "red_packet": "红包活动",
    "red_packet_claim": "红包领取记录",
    "distribution_relation": "分销关系",
    "distribution_record": "分销佣金记录",
    "invoice_request": "开票申请",
    "notice": "公告群发",
    "user_notice": "站内通知收件箱",
    "notification_template": "通知模板（新增）",
    "file": "上传文件元数据（新增）",
    "article": "资讯文章",
    "agreement": "协议版本",
    "banner": "广告位",
    "setting": "租户配置项",
    "dict_item": "数据字典",
    "sensitive_word": "敏感词",
    "moderation_log": "内容审核记录",
    "signup_export_log": "报名导出审计",
    "company_resume_view": "企业查看简历记录",
    "region": "行政区划（全局）",
}

# (表, 旧列) -> 规范。values 为旧码 -> 新值；code 为默认值。
STATUS_SPEC = {
    ("admin_menu", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="状态"),
    ("admin_role", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="状态"),
    ("admin_user", "status"): dict(values={1: "active", 0: "disabled"}, default="active", comment="账号状态"),
    ("user", "status"): dict(values={1: "active", 0: "disabled"}, default="active", comment="账号状态"),
    ("company_user", "status"): dict(values={1: "active", 0: "disabled"}, default="active", comment="账号状态"),
    ("company_image", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="状态"),
    ("industry", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="状态"),
    ("job_category", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="状态"),
    ("package", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="状态"),
    ("banner", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="状态"),
    ("dict_item", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="可选性"),
    ("agreement", "status"): dict(new="status", values={1: "published", 0: "draft"}, default="draft", comment="draft/published/archived"),
    ("article", "status"): dict(values={0: "draft", 1: "published", 2: "offline"}, default="draft", comment="draft/published/offline"),
    ("notice", "status"): dict(values={1: "published", 0: "draft"}, default="draft", comment="draft/published"),
    ("job_fair", "status"): dict(values={1: "published", 0: "draft"}, default="draft", comment="draft/published/ended/cancelled"),
    ("chat_conversation", "status"): dict(values={1: "active", 0: "closed"}, default="active", comment="active/closed"),
    ("company_auth", "audit_status"): dict(new="status", values={0: "pending_review", 1: "approved", 2: "rejected"}, default="pending_review", comment="pending_review/approved/rejected"),
    ("job_audit_log", "audit_status"): dict(new="status", values={1: "approved", 2: "rejected"}, default="rejected", comment="approved/rejected"),
    ("job_apply", "apply_status"): dict(
        new="status",
        values={10: "submitted", 20: "viewed", 30: "communicating", 40: "interviewing", 50: "offered", 60: "rejected", 70: "withdrawn"},
        default="submitted",
        comment="submitted/viewed/communicating/interviewing/offered/rejected/withdrawn",
    ),
    ("job_apply_log", "from_status"): dict(new="from_status", values={}, default="", comment="原状态"),
    ("job_apply_log", "to_status"): dict(new="to_status", values={}, default="", comment="目标状态"),
    ("interview", "interview_status"): dict(
        new="status",
        values={10: "pending", 20: "confirmed", 30: "completed", 40: "cancelled", 50: "no_show"},
        default="pending",
        comment="pending/confirmed/completed/cancelled/no_show",
    ),
    ("live_room", "live_status"): dict(values={10: "scheduled", 20: "live", 30: "ended"}, default="scheduled", comment="scheduled/live/ended/cancelled"),
    ("live_room", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="启停"),
    ("red_packet", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="启停"),
    ("red_packet_claim", "claim_status"): dict(new="status", values={10: "pending", 20: "claimed", 30: "closed"}, default="pending", comment="pending/claimed/closed"),
    ("event_signup", "status"): dict(values={10: "pending", 20: "confirmed", 30: "cancelled", 40: "rejected"}, default="pending", comment="pending/confirmed/cancelled/rejected"),
    ("feedback", "status"): dict(values={0: "pending", 1: "resolved"}, default="pending", comment="pending/processing/resolved/closed"),
    ("report", "handle_status"): dict(new="status", values={10: "pending", 20: "upheld", 30: "closed"}, default="pending", comment="pending/processing/upheld/rejected/closed"),
    ("payment_order", "pay_status"): dict(new="status", values={10: "pending_payment", 20: "paid", 30: "cancelled", 40: "refunded"}, default="pending_payment", comment="pending_payment/paid/cancelled/expired/refunding/refunded"),
    ("company_package_order", "order_status"): dict(new="status", values={10: "pending_payment", 20: "active", 30: "expired", 40: "closed"}, default="pending_payment", comment="pending_payment/active/expired/closed"),
    ("job_top_order", "order_status"): dict(new="status", values={10: "pending_payment", 20: "active", 30: "expired", 40: "closed"}, default="pending_payment", comment="pending_payment/active/expired/closed"),
    ("distribution_record", "commission_status"): dict(new="status", values={10: "pending", 20: "settled", 30: "cancelled"}, default="pending", comment="pending/settled/cancelled"),
    ("invoice_request", "status"): dict(values={0: "pending", 1: "issued", 2: "rejected"}, default="pending", comment="pending/issuing/issued/rejected/cancelled"),
    ("admin_operation_log", "status"): dict(new="result", values={0: "success", 1: "failed"}, default="success", comment="success/failed"),
    ("resume", "status"): dict(values={1: "active", 0: "blocked"}, default="active", comment="active/blocked"),
    ("resume", "job_status"): dict(values={10: "looking", 20: "open", 30: "not_looking"}, default="looking", comment="looking/open/not_looking"),
}

# 字典型枚举：旧库没有写清码值的，标记 verify，迁移前必须人工核对
STATUS_SPEC.update({
    ("sensitive_word", "level"): dict(values={1: "review", 2: "block"}, default="review", comment="block/review"),
    ("red_packet", "status"): dict(values={1: "active", 0: "disabled"}, default="disabled", comment="scheduled/active/ended/disabled"),
    ("interview", "interview_type"): dict(new="type", values={1: "onsite", 2: "video", 3: "phone"}, default="onsite", comment="onsite/video/phone"),
    ("invoice_request", "title_type"): dict(new="type", values={1: "company", 2: "personal"}, default="company", comment="personal/company"),
    ("resume_attachment", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="enabled/disabled"),
    ("distribution_relation", "status"): dict(values={1: "enabled", 0: "disabled"}, default="enabled", comment="enabled/disabled"),
})

DICT_SPEC = {
    ("job", "employment_type"): dict(values={1: "full_time", 2: "part_time", 3: "internship"}, default="full_time", comment="full_time/part_time/internship"),
    ("job", "experience_level"): dict(values={0: "none", 1: "under_1", 2: "one_to_3", 3: "three_to_5", 4: "five_to_10", 5: "over_10"}, default="none", comment="经验档位", verify=True),
    ("job", "education_level"): dict(values={0: "none", 1: "high_school", 2: "associate", 3: "bachelor", 4: "master", 5: "doctor"}, default="none", comment="学历档位", verify=True),
    ("resume", "education_level"): dict(values={0: "none", 1: "high_school", 2: "associate", 3: "bachelor", 4: "master", 5: "doctor"}, default="none", comment="最高学历", verify=True),
    ("resume_education", "education_level"): dict(values={0: "none", 1: "high_school", 2: "associate", 3: "bachelor", 4: "master", 5: "doctor"}, default="none", comment="学历", verify=True),
    ("resume", "gender"): dict(values={0: "undisclosed", 1: "male", 2: "female"}, default="undisclosed", comment="性别", verify=True),
    ("user", "gender"): dict(values={0: "undisclosed", 1: "male", 2: "female"}, default="undisclosed", comment="性别", verify=True),
}
STATUS_SPEC.update(DICT_SPEC)

# 合并多个旧状态列 -> 单一 status
MERGES = {
    "job": dict(
        drop=["audit_status", "publish_status"],
        status=dict(default="draft", comment="draft/pending_review/published/rejected/offline/closed/expired"),
        mapping=[
            ("publish_status=10", "draft", "草稿"),
            ("audit_status=0 AND publish_status=20", "pending_review", "待审核"),
            ("audit_status=1 AND publish_status=20", "published", "已发布"),
            ("audit_status=2", "rejected", "审核驳回"),
            ("publish_status=30", "offline", "已下线"),
            ("publish_status=40", "closed", "已招满"),
            ("expires_at < NOW()", "expired", "到期（定时任务推进）"),
        ],
    ),
    "company": dict(
        drop=["audit_status", "status"],
        status=dict(default="pending_review", comment="pending_review/active/rejected/disabled/closed"),
        mapping=[
            ("audit_status=0", "pending_review", "待审核"),
            ("audit_status=1 AND status=1", "active", "已通过并启用"),
            ("audit_status=2", "rejected", "审核驳回"),
            ("status=0", "disabled", "平台停用"),
        ],
    ),
}

# 列改名：统一到契约字段名（键为旧库列名或经金额/状态转换后的列名）
RENAMES = {
    "job": {
        "refresh_at": "refreshed_at"
    },
    "resume": {
        "realname": "name"
    },
    "job_apply": {
        "apply_source": "source"
    },
    "interview": {
        "interview_round": "round",
        "interview_type": "type",
        "address": "location"
    },
    "article": {
        "cover": "cover_url"
    },
    "job_fair": {
        "address": "venue"
    },
    "event_signup": {
        "mobile": "phone"
    },
    "banner": {
        "target_client": "client"
    },
    "sensitive_word": {
        "word": "keyword",
        "status": "enabled"
    },
    "notice": {
        "publish_at": "published_at"
    },
    "agreement": {
        "type": "code"
    },
    "report": {
        "content": "description"
    },
    "live_room": {
        "cover_image": "cover_url"
    },
    "file": {
        "size_bytes": "size"
    },
    "company_image": {
        "image_url": "url"
    },
    "admin_user": {
        "nickname": "name"
    },
    "red_packet": {
        "total_amount_cent": "amount_total_cent",
        "min_amount_cent": "per_user_min_cent",
        "max_amount_cent": "per_user_max_cent",
        "claimed_quantity": "claim_count"
    },
    "resume_education": {
        "school_name": "school",
        "education_level": "degree",
        "start_date": "start_on",
        "end_date": "end_on"
    },
    "resume_work": {
        "position_name": "position",
        "start_date": "start_on",
        "end_date": "end_on"
    },
    "resume_project": {
        "project_name": "name",
        "role_name": "role",
        "start_date": "start_on",
        "end_date": "end_on"
    },
    "resume_attachment": {
        "file_url": "url",
        "file_name": "name",
        "file_size": "size"
    }
}

BOOL_COL_LIST = [
    [
        "sensitive_word",
        "enabled",
        1
    ]
]
BOOL_COLS = {(t, c): d for t, c, d in BOOL_COL_LIST}

# 契约有、旧库没有的列
EXTRA_KEYS = {
    "job": [["tenant_id", "deleted_at"]],
}

EXTRA_COLUMNS = {
    "job": [
        [
            "deleted_at",
            "datetime",
            "DEFAULT NULL",
            "软删时间，90 天后物理清理"
        ],
        [
            "published_at",
            "datetime",
            "DEFAULT NULL",
            "\u9996\u6b21\u53d1\u5e03\uff08\u5ba1\u6838\u901a\u8fc7\uff09\u65f6\u95f4"
        ],
        [
            "expires_at",
            "datetime",
            "DEFAULT NULL",
            "\u5230\u671f\u65f6\u95f4\uff0c\u5b9a\u65f6\u4efb\u52a1\u63a8\u8fdb expired"
        ],
        [
            "offline_reason",
            "varchar(255)",
            "NOT NULL DEFAULT ''",
            "\u4e0b\u7ebf\u539f\u56e0"
        ]
    ],
    "resume_education": [
        [
            "is_full_time",
            "tinyint(1)",
            "NOT NULL DEFAULT 1",
            "\u662f\u5426\u5168\u65e5\u5236"
        ]
    ],
    "resume_work": [
        [
            "is_current",
            "tinyint(1)",
            "NOT NULL DEFAULT 0",
            "\u662f\u5426\u5728\u804c"
        ]
    ],
    "resume_project": [
        [
            "link_url",
            "varchar(500)",
            "DEFAULT NULL",
            "\u9879\u76ee\u94fe\u63a5"
        ]
    ],
    "resume_attachment": [
        [
            "file_id",
            "bigint unsigned",
            "NOT NULL DEFAULT 0",
            "\u9644\u4ef6\u6587\u4ef6 ID"
        ]
    ],
    "company_image": [
        [
            "file_id",
            "bigint unsigned",
            "NOT NULL DEFAULT 0",
            "\u6587\u4ef6 ID"
        ]
    ],
    "admin_user": [
        [
            "phone",
            "varchar(20)",
            "NOT NULL DEFAULT ''",
            "\u624b\u673a\u53f7"
        ],
        [
            "email",
            "varchar(100)",
            "NOT NULL DEFAULT ''",
            "\u90ae\u7bb1"
        ]
    ],
    "feedback": [
        [
            "type",
            "varchar(20)",
            "NOT NULL DEFAULT 'other'",
            "suggestion/bug/experience/other"
        ],
        [
            "images",
            "json",
            "DEFAULT NULL",
            "\u56fe\u7247\u6587\u4ef6 ID \u5217\u8868"
        ],
        [
            "page_url",
            "varchar(500)",
            "DEFAULT NULL",
            "\u53cd\u9988\u9875\u9762\u5730\u5740"
        ],
        [
            "app_version",
            "varchar(50)",
            "DEFAULT NULL",
            "\u5ba2\u6237\u7aef\u7248\u672c"
        ],
        [
            "device",
            "varchar(100)",
            "DEFAULT NULL",
            "\u8bbe\u5907\u4e0e\u7cfb\u7edf\u4fe1\u606f"
        ]
    ],
    "sensitive_word": [
        [
            "hit_count",
            "int",
            "NOT NULL DEFAULT 0",
            "\u547d\u4e2d\u6b21\u6570"
        ]
    ],
    "banner": [
        [
            "subtitle",
            "varchar(255)",
            "NOT NULL DEFAULT ''",
            "\u526f\u6807\u9898"
        ]
    ],
    "interview": [
        [
            "duration_minutes",
            "int",
            "NOT NULL DEFAULT 0",
            "\u9762\u8bd5\u65f6\u957f\uff08\u5206\u949f\uff09"
        ],
        [
            "confirmed_at",
            "datetime",
            "DEFAULT NULL",
            "\u6c42\u804c\u8005\u786e\u8ba4\u65f6\u95f4"
        ],
        [
            "canceled_reason",
            "varchar(255)",
            "NOT NULL DEFAULT ''",
            "\u53d6\u6d88\u539f\u56e0"
        ]
    ],
    "job_fair": [
        [
            "type",
            "varchar(20)",
            "NOT NULL DEFAULT 'offline'",
            "offline/online"
        ],
        [
            "signup_deadline",
            "datetime",
            "DEFAULT NULL",
            "\u62a5\u540d\u622a\u6b62\u65f6\u95f4"
        ]
    ],
    "event_signup": [
        [
            "source",
            "varchar(20)",
            "NOT NULL DEFAULT 'app'",
            "app/miniapp/admin"
        ]
    ],
    "notice": [
        [
            "is_pinned",
            "tinyint(1)",
            "NOT NULL DEFAULT 0",
            "\u662f\u5426\u7f6e\u9876"
        ]
    ],
    "chat_message": [
        [
            "type",
            "varchar(16)",
            "NOT NULL DEFAULT 'text'",
            "text/image/file/system"
        ],
        [
            "file_id",
            "bigint unsigned",
            "NOT NULL DEFAULT 0",
            "\u9644\u4ef6\u6587\u4ef6 ID"
        ],
        [
            "client_msg_id",
            "varchar(64)",
            "NOT NULL DEFAULT ''",
            "\u5ba2\u6237\u7aef\u6d88\u606f ID\uff0c\u7528\u4e8e\u53bb\u91cd"
        ]
    ],
    "user_notice": [
        [
            "read_at",
            "datetime",
            "DEFAULT NULL",
            "\u8bfb\u53d6\u65f6\u95f4"
        ],
        [
            "link_type",
            "varchar(20)",
            "NOT NULL DEFAULT ''",
            "\u8df3\u8f6c\u7c7b\u578b"
        ],
        [
            "link_value",
            "varchar(255)",
            "NOT NULL DEFAULT ''",
            "\u8df3\u8f6c\u503c"
        ]
    ],
    "report": [
        [
            "evidence_urls",
            "json",
            "DEFAULT NULL",
            "\u8bc1\u636e\u56fe\u7247\u6587\u4ef6 ID \u5217\u8868"
        ],
        [
            "contact",
            "varchar(100)",
            "NOT NULL DEFAULT ''",
            "\u8054\u7cfb\u65b9\u5f0f"
        ],
        [
            "anonymous",
            "tinyint(1)",
            "NOT NULL DEFAULT 0",
            "\u662f\u5426\u533f\u540d"
        ],
        [
            "result",
            "varchar(255)",
            "NOT NULL DEFAULT ''",
            "\u5904\u7406\u7ed3\u679c\u8bf4\u660e"
        ],
        [
            "penalty",
            "varchar(100)",
            "NOT NULL DEFAULT ''",
            "\u5904\u7f6e\u63aa\u65bd"
        ]
    ],
    "live_room": [
        [
            "reserve_count",
            "int",
            "NOT NULL DEFAULT 0",
            "\u9884\u7ea6\u4eba\u6570"
        ]
    ],
    "package": [
        [
            "original_price_cent",
            "bigint",
            "NOT NULL DEFAULT 0",
            "\u5212\u7ebf\u4ef7\uff08\u5206\uff09"
        ],
        [
            "features",
            "json",
            "DEFAULT NULL",
            "\u529f\u80fd\u70b9\u5217\u8868"
        ],
        [
            "is_recommended",
            "tinyint(1)",
            "NOT NULL DEFAULT 0",
            "\u662f\u5426\u63a8\u8350"
        ],
        [
            "boost_count",
            "int",
            "NOT NULL DEFAULT 0",
            "\u7b80\u5386\u5237\u65b0/\u52a0\u6743\u6b21\u6570"
        ],
        [
            "member_limit",
            "int",
            "NOT NULL DEFAULT 0",
            "\u5b50\u8d26\u53f7\u4e0a\u9650"
        ]
    ],
    "file": [
        [
            "width",
            "int",
            "NOT NULL DEFAULT 0",
            "\u56fe\u7247\u5bbd\u5ea6"
        ],
        [
            "height",
            "int",
            "NOT NULL DEFAULT 0",
            "\u56fe\u7247\u9ad8\u5ea6"
        ]
    ],
    "agreement": [
        [
            "version",
            "varchar(20)",
            "NOT NULL DEFAULT '1.0'",
            "\u7248\u672c\u53f7"
        ],
        [
            "effective_at",
            "datetime",
            "DEFAULT NULL",
            "\u751f\u6548\u65f6\u95f4"
        ],
        [
            "requires_consent",
            "tinyint(1)",
            "NOT NULL DEFAULT 1",
            "\u662f\u5426\u9700\u8981\u7528\u6237\u540c\u610f"
        ]
    ],
    "payment_order": [
        [
            "discount_cent",
            "bigint",
            "NOT NULL DEFAULT 0",
            "\u4f18\u60e0\u91d1\u989d\uff08\u5206\uff09"
        ],
        [
            "payable_cent",
            "bigint",
            "NOT NULL DEFAULT 0",
            "\u5e94\u4ed8\u91d1\u989d\uff08\u5206\uff09"
        ],
        [
            "paid_cent",
            "bigint",
            "NOT NULL DEFAULT 0",
            "\u5b9e\u4ed8\u91d1\u989d\uff08\u5206\uff09"
        ]
    ]
}

# 旧库没写注释的列，补上说明
COLUMN_COMMENTS = {
    "chat_conversation.last_message_at": "\u6700\u540e\u4e00\u6761\u6d88\u606f\u65f6\u95f4",
    "chat_message.conversation_id": "\u4f1a\u8bdd ID",
    "chat_message.sender_id": "\u53d1\u9001\u8005 ID\uff08user_id \u6216 company_user_id\uff09",
    "chat_message.content": "\u6d88\u606f\u5185\u5bb9",
    "chat_message.read_at": "\u5bf9\u65b9\u8bfb\u53d6\u65f6\u95f4",
    "feedback.replied_at": "\u56de\u590d\u65f6\u95f4",
    "feedback.replied_by": "\u56de\u590d\u4eba\uff08\u540e\u53f0\u7ba1\u7406\u5458\uff09",
    "moderation_log.biz_id": "\u4e1a\u52a1\u5bf9\u8c61 ID",
    "moderation_log.field": "\u547d\u4e2d\u7684\u5b57\u6bb5",
    "moderation_log.level": "1=\u63d0\u9192 2=\u62e6\u622a",
    "moderation_log.hit_words": "\u547d\u4e2d\u8bcd\uff0c\u9017\u53f7\u5206\u9694",
    "moderation_log.excerpt": "\u547d\u4e2d\u7247\u6bb5",
    "moderation_log.operator_type": "system/user/company/admin",
    "moderation_log.operator_id": "\u64cd\u4f5c\u4eba ID",
    "sensitive_word.keyword": "\u654f\u611f\u8bcd",
    "sensitive_word.enabled": "\u662f\u5426\u542f\u7528",
    "sensitive_word.remark": "\u5907\u6ce8",
    "dict_item.sort": "\u6392\u5e8f",
    "dict_item.remark": "\u5907\u6ce8"
}

NEW_TABLES = {
    "file": dict(
        scope="tenant",
        comment=TABLE_COMMENTS["file"],
        columns=[
            ("purpose", "varchar(32)", "NOT NULL DEFAULT 'resume'", "用途：avatar/logo/license/resume/article/job_image/other"),
            ("storage", "varchar(16)", "NOT NULL DEFAULT 'oss'", "oss/local"),
            ("object_key", "varchar(255)", "NOT NULL", "对象存储 key，含租户前缀"),
            ("url", "varchar(500)", "NOT NULL DEFAULT ''", "访问地址（私有桶为签名地址）"),
            ("name", "varchar(200)", "NOT NULL DEFAULT ''", "原始文件名"),
            ("mime", "varchar(100)", "NOT NULL DEFAULT ''", "MIME"),
            ("size_bytes", "bigint", "NOT NULL DEFAULT 0", "字节数"),
            ("checksum", "varchar(64)", "NOT NULL DEFAULT ''", "sha256，用于秒传与去重"),
            ("scan_status", "varchar(16)", "NOT NULL DEFAULT 'pending'", "pending/clean/infected/failed"),
            ("owner_type", "varchar(16)", "NOT NULL DEFAULT 'user'", "user/company/admin"),
            ("owner_id", "bigint unsigned", "NOT NULL DEFAULT 0", "上传者 ID"),
            ("expires_at", "datetime DEFAULT NULL", "", "临时文件过期清理时间"),
        ],
        unique=[["object_key"]],
        keys=[["owner_type", "owner_id"], ["checksum"]],
    ),
    "notification_template": dict(
        scope="tenant",
        comment=TABLE_COMMENTS["notification_template"],
        columns=[
            ("code", "varchar(64)", "NOT NULL", "模板码，如 application_received"),
            ("name", "varchar(100)", "NOT NULL DEFAULT ''", "模板名称"),
            ("channel", "varchar(16)", "NOT NULL DEFAULT 'inapp'", "inapp/sms/email/wechat_subscribe"),
            ("scene", "varchar(32)", "NOT NULL DEFAULT 'system'", "application/interview/audit/order/quota/announcement/system"),
            ("title", "varchar(200)", "NOT NULL DEFAULT ''", "标题模板，{{var}} 占位"),
            ("body", "text", "", "正文模板"),
            ("variables", "json DEFAULT NULL", "", "可用变量说明"),
            ("wechat_template_id", "varchar(128)", "NOT NULL DEFAULT ''", "公众号模板消息 ID"),
            ("is_enabled", "tinyint(1)", "NOT NULL DEFAULT 1", "是否启用"),
            ("updated_by", "bigint unsigned", "NOT NULL DEFAULT 0", "最后修改人（后台管理员）"),
            ("remark", "varchar(255)", "NOT NULL DEFAULT ''", "说明"),
        ],
        unique=[["code", "channel"]],
        keys=[["scene"]],
    ),
    "region": dict(
        scope="global",
        comment=TABLE_COMMENTS["region"],
        columns=[
            ("code", "varchar(12)", "NOT NULL", "6 位行政区划代码（GB/T 2260）"),
            ("name", "varchar(64)", "NOT NULL", "名称"),
            ("level", "tinyint", "NOT NULL DEFAULT 1", "1省 2市 3区县"),
            ("parent_code", "varchar(12)", "NOT NULL DEFAULT ''", "上级区划代码，省级为空串"),
            ("province_code", "varchar(12)", "NOT NULL DEFAULT ''", "所属省代码"),
            ("city_code", "varchar(12)", "NOT NULL DEFAULT ''", "所属市代码（省级存自身）"),
            ("sort", "int", "NOT NULL DEFAULT 0", "同级排序"),
            ("status", "varchar(20)", "NOT NULL DEFAULT 'enabled'", "enabled/disabled"),
        ],
        unique=[["code"]],
        keys=[["level", "parent_code"], ["province_code"], ["city_code"]],
    ),
    "payment_refund": dict(
        scope="tenant",
        comment=TABLE_COMMENTS["payment_refund"],
        columns=[
            ("refund_no", "varchar(32)", "NOT NULL", "退款单号（ULID）"),
            ("payment_order_id", "bigint unsigned", "NOT NULL", "原订单"),
            ("amount_cent", "bigint", "NOT NULL DEFAULT 0", "退款金额（分）"),
            ("reason", "varchar(255)", "NOT NULL DEFAULT ''", "退款原因"),
            ("status", "varchar(20)", "NOT NULL DEFAULT 'pending'", "pending/succeeded/failed"),
            ("channel_refund_no", "varchar(64)", "NOT NULL DEFAULT ''", "渠道退款单号"),
            ("refunded_at", "datetime DEFAULT NULL", "", "退款成功时间"),
            ("operator_admin_id", "bigint unsigned", "NOT NULL DEFAULT 0", "操作管理员"),
        ],
        unique=[["refund_no"]],
        keys=[["payment_order_id"]],
    ),
}

PLATFORM_TABLES = {
    "tenant": dict(
        comment="租户主表",
        columns=[
            ("id", "bigint unsigned", "NOT NULL AUTO_INCREMENT", "租户 ID，默认租户固定为 1"),
            ("code", "varchar(32)", "NOT NULL", "租户码 ^[a-z][a-z0-9-]{2,31}$"),
            ("name", "varchar(100)", "NOT NULL", "租户全称"),
            ("short_name", "varchar(50)", "NOT NULL DEFAULT ''", "简称，短信与页面标题用"),
            ("status", "varchar(16)", "NOT NULL DEFAULT 'provisioning'", "provisioning/active/grace/frozen/disabled/archived"),
            ("package_id", "int", "NOT NULL DEFAULT 0", "当前套餐模板"),
            ("contact_name", "varchar(50)", "NOT NULL DEFAULT ''", "商务联系人"),
            ("contact_mobile", "varchar(20)", "NOT NULL DEFAULT ''", "商务联系电话"),
            ("contact_email", "varchar(100)", "NOT NULL DEFAULT ''", "商务邮箱"),
            ("timezone", "varchar(32)", "NOT NULL DEFAULT 'Asia/Shanghai'", "时区"),
            ("locale", "varchar(16)", "NOT NULL DEFAULT 'zh-CN'", "语言"),
            ("logo_url", "varchar(500)", "NOT NULL DEFAULT ''", "品牌 Logo"),
            ("theme_color", "varchar(16)", "NOT NULL DEFAULT '#1677ff'", "主题色"),
            ("primary_domain", "varchar(128)", "NOT NULL DEFAULT ''", "冗余主域名"),
            ("trial_ends_at", "datetime DEFAULT NULL", "", "试用结束"),
            ("expires_at", "datetime DEFAULT NULL", "", "到期时间"),
            ("grace_until", "datetime DEFAULT NULL", "", "宽限截止"),
            ("created_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP", "创建时间"),
            ("updated_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", "更新时间"),
            ("deleted_at", "datetime DEFAULT NULL", "", "软删时间"),
        ],
        unique=[["code"]],
        keys=[["status"], ["expires_at"]],
    ),
    "tenant_domain": dict(
        comment="租户域名",
        columns=[
            ("tenant_id", "bigint unsigned", "NOT NULL", "租户 ID"),
            ("host", "varchar(128)", "NOT NULL", "域名，统一小写去端口"),
            ("type", "varchar(16)", "NOT NULL DEFAULT 'sub'", "primary/sub/custom"),
            ("is_primary", "tinyint(1)", "NOT NULL DEFAULT 0", "每租户仅一条"),
            ("verify_token", "varchar(64)", "NOT NULL DEFAULT ''", "自定义域名 TXT 校验值"),
            ("verified_at", "datetime DEFAULT NULL", "", "校验通过时间"),
            ("ssl_status", "varchar(16)", "NOT NULL DEFAULT 'pending'", "pending/issued/failed"),
            ("status", "varchar(16)", "NOT NULL DEFAULT 'pending'", "pending/verified/failed"),
            ("created_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP", "创建时间"),
            ("updated_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", "更新时间"),
        ],
        unique=[["host"]],
        keys=[["tenant_id", "is_primary"]],
    ),
    "tenant_config": dict(
        comment="租户配置（键值）",
        columns=[
            ("tenant_id", "bigint unsigned", "NOT NULL", "租户 ID"),
            ("config_key", "varchar(64)", "NOT NULL", "配置键"),
            ("value_json", "json DEFAULT NULL", "", "结构化配置值"),
            ("is_secret", "tinyint(1)", "NOT NULL DEFAULT 0", "密钥类只存密文，接口不回显"),
            ("version", "int", "NOT NULL DEFAULT 1", "乐观锁版本"),
            ("created_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP", "创建时间"),
            ("updated_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", "更新时间"),
        ],
        unique=[["tenant_id", "config_key"]],
        keys=[],
    ),
    "tenant_quota": dict(
        comment="租户资源配额",
        columns=[
            ("tenant_id", "bigint unsigned", "NOT NULL", "租户 ID"),
            ("resource", "varchar(32)", "NOT NULL", "job_active/resume_view/storage_mb/admin_seat/sms_daily/api_qps/export_rows"),
            ("limit_value", "bigint", "NOT NULL DEFAULT 0", "上限，0 表示不限"),
            ("used_value", "bigint", "NOT NULL DEFAULT 0", "已用"),
            ("period", "varchar(16)", "NOT NULL DEFAULT 'total'", "none/day/month/total"),
            ("reset_at", "datetime DEFAULT NULL", "", "下次重置时间"),
            ("created_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP", "创建时间"),
            ("updated_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", "更新时间"),
        ],
        unique=[["tenant_id", "resource"]],
        keys=[["reset_at"]],
    ),
    "tenant_subscription": dict(
        comment="租户订阅周期",
        columns=[
            ("tenant_id", "bigint unsigned", "NOT NULL", "租户 ID"),
            ("package_id", "int", "NOT NULL DEFAULT 0", "套餐模板"),
            ("status", "varchar(16)", "NOT NULL DEFAULT 'trial'", "trial/active/grace/frozen/expired"),
            ("start_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP", "开始"),
            ("end_at", "datetime DEFAULT NULL", "", "结束"),
            ("grace_until", "datetime DEFAULT NULL", "", "宽限截止"),
            ("auto_renew", "tinyint(1)", "NOT NULL DEFAULT 0", "自动续费"),
            ("source_order_id", "varchar(32)", "NOT NULL DEFAULT ''", "来源支付订单"),
            ("created_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP", "创建时间"),
            ("updated_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", "更新时间"),
        ],
        unique=[],
        keys=[["tenant_id", "status"], ["end_at"]],
    ),
    "tenant_wechat": dict(
        comment="租户微信配置",
        columns=[
            ("tenant_id", "bigint unsigned", "NOT NULL", "租户 ID"),
            ("channel", "varchar(16)", "NOT NULL", "mp/mini"),
            ("appid", "varchar(64)", "NOT NULL", "应用 appid，全局唯一"),
            ("appsecret_enc", "varchar(255)", "NOT NULL DEFAULT ''", "appsecret 密文"),
            ("token", "varchar(64)", "NOT NULL DEFAULT ''", "服务器校验 token"),
            ("aes_key_enc", "varchar(255)", "NOT NULL DEFAULT ''", "消息加解密 key 密文"),
            ("mch_id", "varchar(64)", "NOT NULL DEFAULT ''", "商户号"),
            ("mch_key_enc", "varchar(255)", "NOT NULL DEFAULT ''", "商户密钥密文"),
            ("cert_path", "varchar(255)", "NOT NULL DEFAULT ''", "证书路径"),
            ("template_ids_json", "json DEFAULT NULL", "", "模板消息 ID 映射"),
            ("status", "varchar(16)", "NOT NULL DEFAULT 'pending'", "pending/active/disabled"),
            ("open_platform_appid", "varchar(64)", "NOT NULL DEFAULT ''", "所属开放平台主体"),
            ("unionid_ready", "tinyint(1)", "NOT NULL DEFAULT 0", "公众号与小程序是否同一开放平台"),
            ("key_version", "int", "NOT NULL DEFAULT 1", "密文密钥版本"),
            ("created_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP", "创建时间"),
            ("updated_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", "更新时间"),
        ],
        unique=[["appid"], ["tenant_id", "channel"]],
        keys=[["status"]],
    ),
    "platform_impersonation_log": dict(
        comment="平台代操作审计（append-only）",
        columns=[
            ("id", "char(26)", "NOT NULL", "ULID"),
            ("tenant_id", "bigint unsigned", "NOT NULL", "目标租户"),
            ("tenant_name", "varchar(100)", "NOT NULL DEFAULT ''", "目标租户名（冗余）"),
            ("platform_admin_id", "bigint unsigned", "NOT NULL", "平台操作者"),
            ("platform_admin_name", "varchar(64)", "NOT NULL DEFAULT ''", "平台操作者名（冗余）"),
            ("ticket_id", "varchar(64)", "NOT NULL", "票据编号，与 token imp 对应"),
            ("scope", "varchar(16)", "NOT NULL DEFAULT 'readonly'", "readonly/full"),
            ("reason", "varchar(255)", "NOT NULL", "进入原因"),
            ("started_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP", "开始"),
            ("ended_at", "datetime DEFAULT NULL", "", "结束"),
            ("duration_sec", "int", "NOT NULL DEFAULT 0", "时长（秒）"),
            ("ip", "varchar(45)", "NOT NULL DEFAULT ''", "来源 IP"),
            ("user_agent", "varchar(255)", "NOT NULL DEFAULT ''", "UA"),
            ("modules", "json DEFAULT NULL", "", "访问过的模块摘要"),
            ("write_actions", "json DEFAULT NULL", "", "写操作计数与首条摘要"),
        ],
        unique=[["ticket_id"]],
        keys=[["tenant_id", "started_at"], ["platform_admin_id", "started_at"]],
        primary="id",
    ),
    "tenant_operation_log": dict(
        comment="租户侧操作审计（含平台代操作标记）",
        columns=[
            ("tenant_id", "bigint unsigned", "NOT NULL", "租户 ID"),
            ("actor_type", "varchar(16)", "NOT NULL DEFAULT 'tenant_admin'", "tenant_admin/platform"),
            ("actor_id", "bigint unsigned", "NOT NULL DEFAULT 0", "真实操作者 ID"),
            ("actor_name", "varchar(64)", "NOT NULL DEFAULT ''", "操作者名（冗余）"),
            ("impersonation_id", "char(26)", "NOT NULL DEFAULT ''", "平台进入时关联 ticket 日志 id"),
            ("module", "varchar(32)", "NOT NULL DEFAULT ''", "模块"),
            ("action", "varchar(64)", "NOT NULL DEFAULT ''", "操作"),
            ("target_type", "varchar(32)", "NOT NULL DEFAULT ''", "对象类型"),
            ("target_id", "bigint unsigned", "NOT NULL DEFAULT 0", "对象 ID"),
            ("detail_json", "json DEFAULT NULL", "", "变更前后摘要"),
            ("ip", "varchar(45)", "NOT NULL DEFAULT ''", "来源 IP"),
            ("result", "varchar(16)", "NOT NULL DEFAULT 'success'", "success/failed"),
            ("created_at", "datetime", "NOT NULL DEFAULT CURRENT_TIMESTAMP", "时间"),
        ],
        unique=[],
        keys=[["tenant_id", "created_at"], ["tenant_id", "actor_type", "created_at"], ["impersonation_id"]],
    ),
}

TENANT_GROUPS = [
    ("账号与权限", ["user", "admin_user", "admin_role", "admin_operation_log"]),
    ("企业与职位", ["company", "company_user", "company_auth", "company_image", "job", "job_audit_log"]),
    ("简历与投递", ["resume", "resume_education", "resume_work", "resume_project", "resume_attachment",
                    "job_apply", "job_apply_log", "interview", "company_resume_view", "favorite"]),
    ("沟通与通知", ["chat_conversation", "chat_message", "user_notice", "notification_template", "notice"]),
    ("交易与发票", ["payment_order", "payment_refund", "company_package_order", "job_top_order", "invoice_request"]),
    ("运营与内容", ["job_fair", "event_signup", "live_room", "red_packet", "red_packet_claim",
                    "distribution_relation", "distribution_record", "article", "banner", "agreement"]),
    ("审核与反馈", ["report", "feedback", "moderation_log", "sensitive_word"]),
    ("系统与字典", ["setting", "dict_item", "file", "browse_history", "signup_export_log"]),
]

PLATFORM_ORDER = ["tenant", "tenant_domain", "tenant_config", "tenant_quota",
                  "tenant_subscription", "tenant_wechat", "tenant_operation_log",
                  "platform_impersonation_log"]
GLOBAL_ORDER = ["admin_menu", "industry", "job_category", "package", "region"]
MONEY_TYPES = {"decimal(10,2)", "decimal(12,2)"}
BOOL_PREFIX = ("is_", "has_", "can_", "enable")


ALTER_COL_RE = re.compile(
    r"ALTER TABLE\s+`?(\w+)`?\s+ADD COLUMN\s+`?(\w+)`?\s+"
    r"([a-zA-Z]+(?:\([^)]*\))?(?:\s+unsigned)?)"
    r"((?:(?!'\s*[,);]).)*)",
    re.I,
)


def split_attrs(attrs):
    comment = ""
    match = re.search(r"COMMENT\s+'((?:[^']|'')*)'", attrs)
    if match:
        comment = match.group(1).replace("''", "'")
        attrs = attrs[: match.start()] + attrs[match.end():]
    attrs = re.sub(r"\s+AFTER\s+`?\w+`?", "", attrs, flags=re.I)
    attrs = re.sub(r"^NULL\s+(?=DEFAULT)", "", attrs.strip(), flags=re.I)
    return re.sub(r"\s+", " ", attrs).strip().rstrip(",").strip(), comment


def read_legacy():
    tables, order = {}, []
    for path in sorted(LEGACY.glob("*.sql")) + sorted((LEGACY / "patches").glob("*.sql")):
        if not path.is_file():
            continue
        text = path.read_text(encoding="utf-8")
        for match in re.finditer(r"CREATE TABLE\s+(?:IF NOT EXISTS\s+)?`?(\w+)`?\s*\((.*?)\n\)", text, re.S | re.I):
            name = match.group(1).replace(PREFIX, "")
            columns, keys = [], []
            for line in match.group(2).split("\n"):
                line = line.strip().rstrip(",")
                if not line or line.upper().startswith("PRIMARY KEY"):
                    continue
                km = re.match(r"(UNIQUE\s+)?KEY\s+`?(\w+)`?\s*\(([^)]*)\)", line, re.I)
                if km:
                    keys.append((bool(km.group(1)), [c.strip().strip("`") for c in km.group(3).split(",")]))
                    continue
                cm = re.match(r"`(\w+)`\s+([a-zA-Z]+(?:\([^)]*\))?(?:\s+unsigned)?)(.*)$", line)
                if cm:
                    columns.append(dict(name=cm.group(1), type=cm.group(2).lower(), attrs=cm.group(3).strip()))
            if name not in tables:
                tables[name] = dict(name=name, columns=columns, keys=keys, source=path.name)
                order.append(name)
            else:
                existing = {c["name"] for c in tables[name]["columns"]}
                tables[name]["columns"] += [c for c in columns if c["name"] not in existing]
        for match in ALTER_COL_RE.finditer(text):
            name = match.group(1).replace(PREFIX, "")
            if name not in tables or any(c["name"] == match.group(2) for c in tables[name]["columns"]):
                continue
            attrs = match.group(4).replace("''", "'").strip()
            tables[name]["columns"].append(dict(name=match.group(2), type=match.group(3).lower(), attrs=attrs))
    return tables, order


def build_tenant_table(name, src):
    merge = MERGES.get(name, {})
    dropped = set(merge.get("drop", []))
    renamed = RENAMES.get(name, {})
    extra = EXTRA_COLUMNS.get(name, [])
    columns = [dict(name="id", type="bigint unsigned", attrs="NOT NULL AUTO_INCREMENT", comment="主键")]
    changes = []
    for column in src["columns"]:
        col, typ = column["name"], column["type"]
        attrs, comment = split_attrs(column["attrs"])
        if col == "id":
            continue
        if col in dropped:
            changes.append((col, "-", "合并进 status"))
            continue
        spec = STATUS_SPEC.get((name, col))
        if spec:
            new_name = spec.get("new", col)
            new_attrs = "NOT NULL DEFAULT ''" if spec["default"] == "" else f"NOT NULL DEFAULT '{spec['default']}'"
            columns.append(dict(name=new_name, type="varchar(20)", attrs=new_attrs, comment=spec["comment"]))
            if new_name != col:
                changes.append((col, new_name, "改名并枚举化"))
            else:
                changes.append((col, new_name, f"{typ} → varchar(20)"))
            continue
        if typ in MONEY_TYPES:
            new_name = col if col.endswith("_cent") else col + "_cent"
            columns.append(dict(name=new_name, type="bigint", attrs="NOT NULL DEFAULT 0", comment=comment + "（分）"))
            changes.append((col, new_name, "decimal → bigint，×100 存分"))
            continue
        new_type = "tinyint(1)" if typ == "tinyint" and col.startswith(BOOL_PREFIX) else typ
        if not attrs:
            attrs = "NULL" if typ.startswith(("text", "tinytext", "mediumtext", "longtext", "json", "blob")) else "NOT NULL DEFAULT ''"
        columns.append(dict(name=col, type=new_type, attrs=attrs, comment=comment))

    for column in columns:
        target = renamed.get(column["name"])
        if not target:
            continue
        changes.append((column["name"], target, "改名为与契约一致"))
        column["name"] = target
        bool_default = BOOL_COLS.get((name, target))
        if bool_default is not None:
            column["type"] = "tinyint(1)"
            column["attrs"] = "NOT NULL DEFAULT %d" % bool_default
    for extra_column in extra:
        if any(c["name"] == extra_column[0] for c in columns):
            continue
        columns.append(dict(name=extra_column[0], type=extra_column[1],
                            attrs=extra_column[2], comment=extra_column[3]))
    if merge.get("status"):
        status = merge["status"]
        columns.insert(1, dict(name="status", type="varchar(20)", attrs=f"NOT NULL DEFAULT '{status['default']}'",
                               comment=status["comment"]))
    columns.insert(1, dict(name="tenant_id", type="bigint unsigned", attrs="NOT NULL DEFAULT 0", comment="租户 ID"))

    for audit in ("created_at", "updated_at"):
        for column in [c for c in columns if c["name"] == audit]:
            columns.remove(column)
            columns.append(column)
    names = [c["name"] for c in columns]
    if "created_at" not in names:
        columns.append(dict(name="created_at", type="datetime", attrs="NOT NULL DEFAULT CURRENT_TIMESTAMP", comment="创建时间"))
    if "updated_at" not in names:
        columns.append(dict(name="updated_at", type="datetime",
                            attrs="NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", comment="更新时间"))

    keys = []
    for unique, cols in src["keys"]:
        cols = [renamed.get(c, c) for c in cols]
        if any(c not in names for c in cols):
            if unique:
                raise SystemExit(f"{name}: 唯一键 {cols} 引用了已删除的列")
            continue
        keys.append((unique, cols if cols[0] == "tenant_id" else ["tenant_id"] + cols))
    if "status" in names:
        keys.append((False, ["tenant_id", "status", "created_at"]))
    for extra in EXTRA_KEYS.get(name, []):
        keys.append((False, extra))
    keys.append((False, ["tenant_id", "created_at"]))
    return dict(name=name, scope="tenant", comment=TABLE_COMMENTS.get(name, name), columns=columns,
                keys=dedupe_keys(keys), source=src["source"], changes=changes)


def build_new_table(name, spec):
    scope = spec["scope"]
    has_id = any(c[0] == "id" for c in spec["columns"])
    columns = []
    if not has_id:
        columns.append(dict(name="id", type="bigint unsigned", attrs="NOT NULL AUTO_INCREMENT", comment="主键"))
    if scope == "tenant":
        columns.append(dict(name="tenant_id", type="bigint unsigned", attrs="NOT NULL DEFAULT 0", comment="租户 ID"))
    for col, typ, attrs, comment in spec["columns"]:
        if not attrs and typ in ("text", "longtext", "mediumtext", "json"):
            attrs = "NULL"
        columns.append(dict(name=col, type=typ, attrs=attrs, comment=comment))
    for audit in ("created_at", "updated_at"):
        for column in [c for c in columns if c["name"] == audit]:
            columns.remove(column)
            columns.append(column)
    names = [c["name"] for c in columns]
    if "created_at" not in names:
        columns.append(dict(name="created_at", type="datetime", attrs="NOT NULL DEFAULT CURRENT_TIMESTAMP", comment="创建时间"))
    if "updated_at" not in names:
        columns.append(dict(name="updated_at", type="datetime",
                            attrs="NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", comment="更新时间"))
    keys = []
    for cols in spec.get("unique", []):
        keys.append((True, cols if scope != "tenant" or cols[0] == "tenant_id" else ["tenant_id"] + cols))
    for cols in spec.get("keys", []):
        keys.append((False, cols if scope != "tenant" or cols[0] == "tenant_id" else ["tenant_id"] + cols))
    return dict(name=name, scope=scope, comment=spec["comment"], columns=columns,
                keys=dedupe_keys(keys), source="新增", changes=[])


def dedupe_keys(keys):
    seen, out = set(), []
    for unique, cols in keys:
        marker = (unique, tuple(cols))
        if marker in seen:
            continue
        seen.add(marker)
        out.append(marker and (unique, cols))
    return out


def index_name(cols):
    name = "_".join(cols)
    if len(name) > 60:
        name = "_".join(c[:10] for c in cols)
    return name


def render_ddl(table):
    lines = [f"CREATE TABLE `{table['name']}` ("]
    for column in table["columns"]:
        piece = f"  `{column['name']}` {column['type']}"
        if column["attrs"]:
            piece += " " + column["attrs"]
        if column["comment"]:
            piece += " COMMENT '" + column["comment"].replace("'", "''") + "'"
        lines.append(piece + ",")
    lines.append("  PRIMARY KEY (`id`),")
    for unique, cols in table["keys"]:
        head = "UNIQUE KEY" if unique else "KEY"
        name = ("uk_" if unique else "idx_") + index_name(cols)
        lines.append(f"  {head} `{name}` ({', '.join('`' + c + '`' for c in cols)}),")
    lines[-1] = lines[-1].rstrip(",")
    comment = table["comment"].replace("'", "''")
    lines.append(f") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='{comment}';")
    return "\n".join(lines)


def render_md_table(table):
    out = [f"### {table['name']}", "", f"{table['comment']}　来源：`{table['source']}`", ""]
    out += ["| 字段 | 类型 | 约束 | 说明 |", "| --- | --- | --- | --- |"]
    for column in table["columns"]:
        attrs = (column["attrs"].replace("ON UPDATE CURRENT_TIMESTAMP", "更新时刷新")
                 .replace("NOT NULL", "非空").replace("DEFAULT CURRENT_TIMESTAMP", "默认当前时间")
                 .replace("CURRENT_TIMESTAMP", "当前时间").replace("DEFAULT", "默认")
                 .replace("AUTO_INCREMENT", "自增"))
        out.append(f"| `{column['name']}` | {column['type']} | {attrs} | {column['comment']} |")
    out.append("")
    unique = [c for u, c in table["keys"] if u]
    normal = [c for u, c in table["keys"] if not u]
    if unique:
        out.append("唯一键：" + "；".join("`(" + ", ".join(c) + ")`" for c in unique))
    if normal:
        out.append("索引：" + "；".join("`(" + ", ".join(c) + ")`" for c in normal))
    out.append("")
    return out

import copy


def strip_tenant(table):
    table = copy.deepcopy(table)
    table["columns"] = [c for c in table["columns"] if c["name"] != "tenant_id"]
    keys = []
    for unique, cols in table["keys"]:
        cols = [c for c in cols if c != "tenant_id"]
        if cols:
            keys.append((unique, cols))
    table["keys"] = dedupe_keys(keys)
    table["scope"] = "global"
    return table


def build_all():
    legacy, order = read_legacy()
    tables = {}
    for name in order:
        if name in GLOBAL:
            tables[name] = strip_tenant(build_tenant_table(name, legacy[name]))
        else:
            tables[name] = build_tenant_table(name, legacy[name])
    for name, spec in NEW_TABLES.items():
        tables[name] = build_new_table(name, spec)
    for name, spec in PLATFORM_TABLES.items():
        tables[name] = build_new_table(name, dict(scope="platform", **spec))
    for table in tables.values():
        for column in table["columns"]:
            if column["name"] == "created_at" and not column["comment"]:
                column["comment"] = "\u521b\u5efa\u65f6\u95f4"
            elif column["name"] == "updated_at" and not column["comment"]:
                column["comment"] = "\u66f4\u65b0\u65f6\u95f4"
            if not column["comment"]:
                column["comment"] = COLUMN_COMMENTS.get(table["name"] + "." + column["name"], "")
    return tables


def emit_schema_md(tables):
    tenant_names = [n for _, group in TENANT_GROUPS for n in group]
    missing = set(tables) - set(tenant_names) - set(GLOBAL_ORDER) - set(PLATFORM_ORDER)
    extra = set(tenant_names) - set(tables)
    if missing or extra:
        raise SystemExit(f"分组与表不一致，缺失 {sorted(missing)}，多余 {sorted(extra)}")

    out = [
        "# 数据库 Schema",
        "",
        "> 由 `tools/db/gen_schema.py` 从旧库 DDL 生成，**不要手改**。改完重跑：`python tools/db/gen_schema.py`。",
        "> 可执行 DDL 见 `docs/db/ddl/`，旧表映射见 `docs/db/legacy-mapping.md`。",
        "",
        f"共 **{len(tables)}** 张表：平台 **{len(PLATFORM_ORDER)}**、全局 **{len(GLOBAL_ORDER)}**、租户 **{len(tenant_names)}**。",
        "",
        "## 约定",
        "",
        "| 项 | 约定 |",
        "| --- | --- |",
        "| 引擎/字符集 | `InnoDB` + `utf8mb4` + `utf8mb4_0900_ai_ci`（MySQL 8.0） |",
        "| 主键 | `id bigint unsigned AUTO_INCREMENT`；平台审计表用 `char(26)` ULID |",
        "| 租户列 | 所有租户表第二列固定 `tenant_id bigint unsigned NOT NULL DEFAULT 0` |",
        "| 唯一键 | 一律以 `tenant_id` 打头，如 `UNIQUE(tenant_id, mobile)`；全局表除外 |",
        "| 索引 | 列表查询走 `(tenant_id, status, created_at)`；每张租户表都建 `(tenant_id, created_at)` |",
        "| 金额 | 一律 `bigint` 存分，列名以 `_cent` 结尾，禁止浮点与 decimal；仅比例类（如 `commission_rate`、经纬度）允许 `decimal` |",
        "| 枚举 | 状态与类型用 `varchar(20)`，取值与 OpenAPI 契约一致，不用 `tinyint` 编码 |",
        "| 布尔 | `tinyint(1)`；优先 `is_`/`has_`/`can_` 前缀，契约已定名的（如 `enabled`）保持契约名 |",
        "| 时间 | `datetime`，应用侧统一按 `Asia/Shanghai` 写入，不存 epoch |",
        "| 外键 | **不建数据库外键**，关联关系由应用层与索引保证 |",
        "| 软删 | `tenant` 注销、`job` 删除用 `deleted_at`（job 保留 90 天后物理清理）；其余业务表硬删 + 审计日志 |",
        "",
    ]

    out += ["## 与契约的命名差异", "",
            "列名已尽量与 OpenAPI 契约对齐（见 `docs/db/legacy-mapping.md` 的列级变化）。以下差异是故意的：", "",
            "| 情形 | 例子 | 如何处理 |",
            "| --- | --- | --- |",
            "| 聚合 DTO | `Order`、`ApplicationSummary`、`Tenant`、`HomeFeed` | 多表 join 或子查询组装，不要求一对一建列 |",
            "| 统计字段 | `tenant.user_count`、`company.job_count`、`is_unread` | SQL 聚合计算，不落库 |",
            "| 嵌套对象 | `city`、`salary`、`company`、`expect` | 由常规列组装成嵌套结构 |",
            "| 契约定名布尔 | `enabled`、`recommended` | 列名保持 `enabled` / `is_recommended`，DTO 层映射一次 |",
            ""]
    out += ["## 平台表（%d）" % len(PLATFORM_ORDER), "",
            "平台库区域，不含 `tenant_id` 语义之外的业务数据；`platform_impersonation_log` 只授 `INSERT`。", ""]
    for name in PLATFORM_ORDER:
        out += render_md_table(tables[name])

    out += ["## 全局表（%d）" % len(GLOBAL_ORDER), "", "跨租户共享的字典与模板，不加 `tenant_id`。", ""]
    for name in GLOBAL_ORDER:
        out += render_md_table(tables[name])

    out += ["## 租户表（%d）" % len(tenant_names), ""]
    for title, names in TENANT_GROUPS:
        out += [f"### {title}", ""]
        for name in names:
            out += render_md_table(tables[name])

    MD_OUT.parent.mkdir(parents=True, exist_ok=True)
    MD_OUT.write_text("\n".join(out).rstrip() + "\n", encoding="utf-8", newline="\n")


def emit_ddl(tables):
    DDL_DIR.mkdir(parents=True, exist_ok=True)
    files = {
        "001_platform.sql": ([tables[n] for n in PLATFORM_ORDER], "平台表：租户、域名、配置、配额、订阅、微信、审计"),
        "002_global.sql": ([tables[n] for n in GLOBAL_ORDER], "全局表：菜单模板、行业、职位分类、套餐、行政区划"),
        "003_tenant.sql": ([tables[n] for n in [x for _, g in TENANT_GROUPS for x in g]], "租户表：全部带 tenant_id"),
    }
    for filename, (items, title) in files.items():
        body = [f"-- {title}",
                "-- 由 tools/db/gen_schema.py 生成，不要手改。",
                "-- MySQL 8.0 / utf8mb4；不建外键。",
                "", "SET NAMES utf8mb4;", ""]
        body += [render_ddl(table) + "\n" for table in items]
        (DDL_DIR / filename).write_text("\n".join(body).rstrip() + "\n", encoding="utf-8", newline="\n")


def emit_mapping(tables):
    origin = {}
    for name, table in tables.items():
        if table["source"] not in ("新增",):
            origin[name] = table
    out = [
        "# 旧库 → 新库映射",
        "",
        "> 由 `tools/db/gen_schema.py` 生成。旧库指 `buildadmin-recruit` 的 `database/`（含 `patches/`）。",
        "> 表名去掉 `lshd_zhaopinhign_` 前缀后基本保持 1:1，便于 binlog 增量与回滚。",
        "",
        "## 1. 表级映射",
        "",
        "| 新表 | 旧表 | 说明 |",
        "| --- | --- | --- |",
    ]
    for name, table in tables.items():
        if table["source"] == "新增":
            out.append(f"| `{name}` | — | 新增：{table['comment']} |")
        else:
            note = "原样迁移 + tenant_id"
            if name in MERGES:
                note = "合并状态列（见下）"
            elif name in RENAMES:
                note = "列改名对齐契约（见下）"
            out.append(f"| `{name}` | `{PREFIX}{name}` | {note} |")

    out += ["", "## 2. 列级变化", "", "只列出需要改写的列；未列出的列按原样迁移。", ""]
    for name, table in tables.items():
        if not table["changes"]:
            continue
        out += [f"### {name}", "", "| 旧列 | 新列 | 变化 |", "| --- | --- | --- |"]
        for old, new, note in table["changes"]:
            out.append(f"| `{old}` | `{new}` | {note} |")
        out.append("")

    out += ["## 3. 状态码映射", "",
            "旧库存 `tinyint` 码，新库统一为契约里的字符串枚举。迁移脚本按此表 `CASE` 转换。", ""]
    verify_items = []
    for (table, column), spec in STATUS_SPEC.items():
        if not spec["values"]:
            continue
        if spec.get("verify"):
            verify_items.append((table, column, spec))
            continue
        new_name = spec.get("new", column)
        pairs = "、".join(f"`{code}` → `{value}`" for code, value in sorted(spec["values"].items()))
        out.append(f"- **{table}.{column} → {new_name}**：{pairs}")
    for table, column, default in BOOL_COL_LIST:
        out.append("- **%s.%s**：旧 `1`/`0` 直接转为布尔列（默认 %d），与契约同名" % (table, column, default))
    for table, merge in MERGES.items():
        out += ["", f"**{table}.status**（合并列）：", "", "| 旧条件 | 新值 | 含义 |", "| --- | --- | --- |"]
        for cond, value, meaning in merge["mapping"]:
            out.append(f"| {cond} | `{value}` | {meaning} |")
    out.append("")

    out += ["", "### 需人工核对的字典映射", "",
            "旧库这几列的码值没有写进字段注释，下表是按常见约定推断的，**迁移前必须**先用 "
            "`SELECT <列>, COUNT(*) FROM <表> GROUP BY 1;` 核对分布再转换。", ""]
    for table, column, spec in verify_items:
        pairs = "、".join(f"`{code}` → `{value}`" for code, value in sorted(spec["values"].items()))
        out.append(f"- **{table}.{column}**：{pairs}")

    out += [
        "",
        "## 4. 迁移脚本要点",
        "",
        "```sql",
        "-- 1) 存量全部归属默认租户",
        "UPDATE {table} SET tenant_id = 1;",
        "",
        "-- 2) 金额转分（逐列显式列出，不用通配）",
        "UPDATE job SET salary_min_cent = ROUND(salary_min * 100), salary_max_cent = ROUND(salary_max * 100);",
        "",
        "-- 3) 状态码转字符串（以投递为例）",
        "UPDATE job_apply SET status = CASE apply_status",
        "  WHEN 10 THEN 'submitted' WHEN 20 THEN 'viewed' WHEN 30 THEN 'communicating'",
        "  WHEN 40 THEN 'interviewing' WHEN 50 THEN 'offered' WHEN 60 THEN 'rejected'",
        "  WHEN 70 THEN 'withdrawn' END;",
        "",
        "-- 4) 职位 / 企业状态合并",
        "UPDATE job SET status = CASE",
        "  WHEN publish_status = 10 THEN 'draft'",
        "  WHEN audit_status = 2 THEN 'rejected'",
        "  WHEN publish_status = 30 THEN 'offline'",
        "  WHEN publish_status = 40 THEN 'closed'",
        "  WHEN audit_status = 0 THEN 'pending_review'",
        "  ELSE 'published' END;",
        "```",
        "",
        "- 唯一键改造前先查重：`SELECT tenant_id, mobile, COUNT(*) FROM user GROUP BY 1,2 HAVING COUNT(*)>1;`",
        "- 金额列改名后旧列不要立刻删，灰度期保留只读，切流稳定后再 `DROP COLUMN`。",
        "- 状态列转换与业务上线解耦：先加新列 → 双写 → 回填 → 切换读 → 删旧列。",
        "",
    ]
    MAP_OUT.write_text("\n".join(out).rstrip() + "\n", encoding="utf-8", newline="\n")


def main():
    tables = build_all()
    # schema.md 与可执行 DDL 现在以 docs/db/ddl 为准；
    # 这里只保留旧库解析能力，输出旧表映射，避免误覆盖已演进的 DDL。
    emit_mapping(tables)
    tenant = sum(1 for t in tables.values() if t["scope"] == "tenant")
    print(f"tables={len(tables)} platform={len(PLATFORM_ORDER)} global={len(GLOBAL_ORDER)} tenant={tenant}")
    print("schema.md 请运行 python tools/db/gen_schema_from_ddl.py；本脚本不再改写 DDL")


if __name__ == "__main__":
    main()