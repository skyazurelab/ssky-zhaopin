package model

// Region 对应全局行政区划表 region（GB/T 2260）。
//
// level 在库内是 tinyint（1 省 / 2 市 / 3 区县），对外由 catalog 域转换为字符串枚举。
type Region struct {
	ID           int64  `orm:"id"            json:"id"`
	Code         string `orm:"code"          json:"code"`
	Name         string `orm:"name"          json:"name"`
	Level        int    `orm:"level"         json:"level"`
	ParentCode   string `orm:"parent_code"   json:"parent_code"`
	ProvinceCode string `orm:"province_code" json:"province_code"`
	CityCode     string `orm:"city_code"     json:"city_code"`
	Sort         int    `orm:"sort"          json:"sort"`
	Status       string `orm:"status"        json:"status"`
}
