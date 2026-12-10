package platform

// defaultDictionaryItem 是单条默认字典项定义。
type defaultDictionaryItem struct {
	Code  string
	Label string
	Sort  int
}

// defaultDictionaries 是开通租户时自动写入的默认字典。
//
// 分组与 catalog 模块的 12 个合法 dict_key 一一对应；码值与小程序 format.js 的映射保持一致。
var defaultDictionaries = map[string][]defaultDictionaryItem{
	"gender": {
		{"male", "男", 1},
		{"female", "女", 2},
		{"undisclosed", "保密", 3},
	},
	"education": {
		{"none", "学历不限", 1},
		{"high_school", "高中", 2},
		{"associate", "大专", 3},
		{"bachelor", "本科", 4},
		{"master", "硕士", 5},
		{"doctor", "博士", 6},
	},
	"experience": {
		{"none", "经验不限", 1},
		{"under_1", "1年以内", 2},
		{"one_to_3", "1-3年", 3},
		{"three_to_5", "3-5年", 4},
		{"five_to_10", "5-10年", 5},
		{"over_10", "10年以上", 6},
	},
	"company_scale": {
		{"under_20", "20人以下", 1},
		{"20_99", "20-99人", 2},
		{"100_499", "100-499人", 3},
		{"500_999", "500-999人", 4},
		{"1000_9999", "1000-9999人", 5},
		{"over_10000", "10000人以上", 6},
	},
	"financing_stage": {
		{"none", "未融资", 1},
		{"angel", "天使轮", 2},
		{"seed", "种子轮", 3},
		{"series_a", "A轮", 4},
		{"series_b", "B轮", 5},
		{"series_c", "C轮", 6},
		{"ipo", "已上市", 7},
	},
	"salary_unit": {
		{"month", "月薪", 1},
		{"year", "年薪", 2},
		{"day", "日薪", 3},
	},
	"job_status": {
		{"looking", "正在找工作", 1},
		{"open", "考虑机会", 2},
		{"not_looking", "暂不考虑", 3},
	},
	"application_status": {
		{"submitted", "已投递", 1},
		{"viewed", "已查看", 2},
		{"communicating", "沟通中", 3},
		{"interviewing", "面试中", 4},
		{"offered", "已录用", 5},
		{"rejected", "不合适", 6},
		{"withdrawn", "已撤回", 7},
	},
	"interview_status": {
		{"pending", "待确认", 1},
		{"confirmed", "已确认", 2},
		{"completed", "已完成", 3},
		{"cancelled", "已取消", 4},
		{"no_show", "未到场", 5},
	},
	"invoice_type": {
		{"normal", "增值税普通发票", 1},
		{"special", "增值税专用发票", 2},
	},
	"feedback_type": {
		{"bug", "功能异常", 1},
		{"suggestion", "产品建议", 2},
		{"complaint", "投诉", 3},
		{"other", "其他", 4},
	},
	"complaint_reason": {
		{"false_info", "虚假信息", 1},
		{"discrimination", "就业歧视", 2},
		{"illegal_fee", "违规收费", 3},
		{"harassment", "骚扰", 4},
		{"other", "其他", 5},
	},
}

// buildDefaultDictionaryRows 将默认字典转为 dict_item 入库行。
// tenant_id 由调用方在事务内填充。
func BuildDefaultDictionaryRows() []map[string]any {
	rows := make([]map[string]any, 0, 80)
	for group, items := range defaultDictionaries {
		for _, item := range items {
			rows = append(rows, map[string]any{
				"dict_key":   group,
				"code":       item.Code,
				"label":      item.Label,
				"sort":       item.Sort,
				"status":     "enabled",
				"value_type": "string",
				"is_system":  1,
				"remark":     "",
			})
		}
	}
	return rows
}
