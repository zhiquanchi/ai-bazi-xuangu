package bazi

// 天干
var TianGan = []string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"}

// 地支
var DiZhi = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}

// 天干五行对应
var TianGanWuXing = map[string]string{
	"甲": "木", "乙": "木",
	"丙": "火", "丁": "火",
	"戊": "土", "己": "土",
	"庚": "金", "辛": "金",
	"壬": "水", "癸": "水",
}

// 地支五行对应
var DiZhiWuXing = map[string]string{
	"子": "水", "亥": "水",
	"寅": "木", "卯": "木",
	"巳": "火", "午": "火",
	"申": "金", "酉": "金",
	"辰": "土", "戌": "土", "丑": "土", "未": "土",
}

// 地支藏干
var DiZhiCangGan = map[string][]string{
	"子": {"癸"},
	"丑": {"己", "癸", "辛"},
	"寅": {"甲", "丙", "戊"},
	"卯": {"乙"},
	"辰": {"戊", "乙", "癸"},
	"巳": {"丙", "庚", "戊"},
	"午": {"丁", "己"},
	"未": {"己", "丁", "乙"},
	"申": {"庚", "壬", "戊"},
	"酉": {"辛"},
	"戌": {"戊", "辛", "丁"},
	"亥": {"壬", "甲"},
}

// 五行生克关系
var WuXingSheng = map[string]string{
	"木": "火", "火": "土", "土": "金", "金": "水", "水": "木",
}
var WuXingKe = map[string]string{
	"木": "土", "土": "水", "水": "火", "火": "金", "金": "木",
}

// BaZi 八字结构
type BaZi struct {
	NianGan  string `json:"nian_gan"`  // 年干
	NianZhi  string `json:"nian_zhi"`  // 年支
	YueGan   string `json:"yue_gan"`   // 月干
	YueZhi   string `json:"yue_zhi"`   // 月支
	RiGan    string `json:"ri_gan"`    // 日干（日主）
	RiZhi    string `json:"ri_zhi"`    // 日支
	ShiGan   string `json:"shi_gan"`   // 时干
	ShiZhi   string `json:"shi_zhi"`   // 时支
	DaYun    string `json:"da_yun"`    // 当前大运
	LiuNian  string `json:"liu_nian"`  // 流年
}

// WuXingCount 五行统计
type WuXingCount struct {
	Mu  int `json:"mu"`  // 木
	Huo int `json:"huo"` // 火
	Tu  int `json:"tu"`  // 土
	Jin int `json:"jin"` // 金
	Shui int `json:"shui"` // 水
}

// BaZiAnalysis 八字分析结果
type BaZiAnalysis struct {
	BaZi        BaZi        `json:"bazi"`
	WuXingCount WuXingCount `json:"wuxing_count"`
	RiZhu       string      `json:"ri_zhu"`       // 日主强弱
	XiYong      string      `json:"xi_yong"`      // 喜用神五行
	JiChou      string      `json:"ji_chou"`      // 忌仇神五行
	FavorSector []string    `json:"favor_sector"` // 有利行业板块
	Description string      `json:"description"`  // 综合描述
}
