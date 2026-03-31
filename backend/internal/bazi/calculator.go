package bazi

import (
	"fmt"
	"time"
)

// Calculate 根据出生时间计算八字
func Calculate(birthTime time.Time, birthHour int) (*BaZi, error) {
	year := birthTime.Year()
	month := int(birthTime.Month())
	day := birthTime.Day()

	nianGanIdx, nianZhiIdx := yearGanZhi(year)
	yueGanIdx, yueZhiIdx := monthGanZhi(year, month)
	riGanIdx, riZhiIdx, err := dayGanZhi(year, month, day)
	if err != nil {
		return nil, err
	}
	shiGanIdx, shiZhiIdx := hourGanZhi(riGanIdx, birthHour)

	// 计算当前流年
	currentYear := time.Now().Year()
	liuNianGanIdx, liuNianZhiIdx := yearGanZhi(currentYear)

	bz := &BaZi{
		NianGan: TianGan[nianGanIdx],
		NianZhi: DiZhi[nianZhiIdx],
		YueGan:  TianGan[yueGanIdx],
		YueZhi:  DiZhi[yueZhiIdx],
		RiGan:   TianGan[riGanIdx],
		RiZhi:   DiZhi[riZhiIdx],
		ShiGan:  TianGan[shiGanIdx],
		ShiZhi:  DiZhi[shiZhiIdx],
		LiuNian: fmt.Sprintf("%s%s", TianGan[liuNianGanIdx], DiZhi[liuNianZhiIdx]),
	}

	// 计算大运（简化算法）
	bz.DaYun = calcDaYun(year, month, yueGanIdx, yueZhiIdx)

	return bz, nil
}

// yearGanZhi 计算年柱干支
func yearGanZhi(year int) (int, int) {
	// 以1984年(甲子年)为基准
	base := 1984
	diff := year - base
	ganIdx := ((diff % 10) + 10) % 10
	zhiIdx := ((diff % 12) + 12) % 12
	return ganIdx, zhiIdx
}

// monthGanZhi 计算月柱干支
func monthGanZhi(year, month int) (int, int) {
	// 月支固定：1月=寅(2), 2月=卯(3)...
	zhiMap := []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 0, 1} // 寅卯辰巳午未申酉戌亥子丑
	zhiIdx := zhiMap[month-1]

	// 月干以年干推算，寅月干 = (年干*2) % 10
	_, nianZhiIdx := yearGanZhi(year)
	_ = nianZhiIdx
	nianGanIdx, _ := yearGanZhi(year)
	ganBase := (nianGanIdx*2 + 2) % 10 // 甲己年寅月起丙，乙庚起戊...
	ganIdx := (ganBase + (month - 1)) % 10

	return ganIdx, zhiIdx
}

// dayGanZhi 计算日柱干支（蔡勒公式简化版）
func dayGanZhi(year, month, day int) (int, int, error) {
	if year < 1900 || year > 2100 {
		return 0, 0, fmt.Errorf("年份超出支持范围(1900-2100)")
	}

	// 以1900/1/1为甲戌日（干支序数=40）为基准计算
	base := time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
	target := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	days := int(target.Sub(base).Hours() / 24)

	// 1900/1/1 甲(0)戌(10)
	ganIdx := (days + 0) % 10
	zhiIdx := (days + 10) % 12
	if ganIdx < 0 {
		ganIdx += 10
	}
	if zhiIdx < 0 {
		zhiIdx += 12
	}
	return ganIdx, zhiIdx, nil
}

// hourGanZhi 计算时柱干支
func hourGanZhi(riGanIdx, hour int) (int, int) {
	// 时支：子时0-1，丑时2-3...
	zhiIdx := (hour / 2) % 12

	// 时干由日干推算
	var ganBase int
	switch riGanIdx % 5 {
	case 0: // 甲己日，子时起甲
		ganBase = 0
	case 1: // 乙庚日，子时起丙
		ganBase = 2
	case 2: // 丙辛日，子时起戊
		ganBase = 4
	case 3: // 丁壬日，子时起庚
		ganBase = 6
	case 4: // 戊癸日，子时起壬
		ganBase = 8
	}
	ganIdx := (ganBase + zhiIdx) % 10
	return ganIdx, zhiIdx
}

// calcDaYun 简化大运计算
func calcDaYun(birthYear, birthMonth, yueGanIdx, yueZhiIdx int) string {
	age := time.Now().Year() - birthYear
	yunIdx := (age / 10) % 60
	ganIdx := (yueGanIdx + yunIdx) % 10
	zhiIdx := (yueZhiIdx + yunIdx) % 12
	return fmt.Sprintf("%s%s", TianGan[ganIdx], DiZhi[zhiIdx])
}

// Analyze 分析八字五行喜忌
func Analyze(bz *BaZi) *BaZiAnalysis {
	analysis := &BaZiAnalysis{
		BaZi: *bz,
	}

	// 统计五行数量（含天干地支）
	allElements := []string{
		TianGanWuXing[bz.NianGan], DiZhiWuXing[bz.NianZhi],
		TianGanWuXing[bz.YueGan], DiZhiWuXing[bz.YueZhi],
		TianGanWuXing[bz.RiGan], DiZhiWuXing[bz.RiZhi],
		TianGanWuXing[bz.ShiGan], DiZhiWuXing[bz.ShiZhi],
	}

	wuXingMap := map[string]*int{
		"木": &analysis.WuXingCount.Mu,
		"火": &analysis.WuXingCount.Huo,
		"土": &analysis.WuXingCount.Tu,
		"金": &analysis.WuXingCount.Jin,
		"水": &analysis.WuXingCount.Shui,
	}

	for _, e := range allElements {
		if ptr, ok := wuXingMap[e]; ok {
			*ptr++
		}
	}

	// 日主五行
	riZhuWuXing := TianGanWuXing[bz.RiGan]

	// 判断日主强弱：支持日主的五行数量
	supportCount := countSupport(bz, riZhuWuXing)
	if supportCount >= 4 {
		analysis.RiZhu = "身强"
	} else {
		analysis.RiZhu = "身弱"
	}

	// 确定喜用神
	analysis.XiYong, analysis.JiChou = determineXiYong(riZhuWuXing, analysis.RiZhu)

	// 根据喜用神推荐行业板块
	analysis.FavorSector = getFavorSectors(analysis.XiYong)

	// 结合大运流年分析
	analysis.Description = generateDescription(analysis, bz)

	return analysis
}

// countSupport 计算支持日主的五行数
func countSupport(bz *BaZi, riZhuWuXing string) int {
	count := 0
	// 比劫（同类）和印星（生我）都算支持
	shengWo := ""
	for e, s := range WuXingSheng {
		if s == riZhuWuXing {
			shengWo = e
		}
	}

	chars := []string{bz.NianGan, bz.NianZhi, bz.YueGan, bz.YueZhi, bz.RiZhi, bz.ShiGan, bz.ShiZhi}
	for _, c := range chars {
		wx := TianGanWuXing[c]
		if wx == "" {
			wx = DiZhiWuXing[c]
		}
		if wx == riZhuWuXing || wx == shengWo {
			count++
		}
	}
	return count
}

// determineXiYong 确定喜用神和忌仇神
func determineXiYong(riZhuWuXing, strength string) (xiYong, jiChou string) {
	if strength == "身弱" {
		// 身弱喜印星（生我者）和比劫（同我者）
		for e, s := range WuXingSheng {
			if s == riZhuWuXing {
				xiYong = e
				break
			}
		}
		if xiYong == "" {
			xiYong = riZhuWuXing
		}
		// 忌食伤（我生者）和财星（我克者）
		jiChou = WuXingSheng[riZhuWuXing]
	} else {
		// 身强喜食伤（泄气）、财星（克）、官杀
		xiYong = WuXingSheng[riZhuWuXing] // 我生者（食伤）
		jiChou = riZhuWuXing               // 同类（比劫）
	}
	return
}

// getFavorSectors 根据喜用神推荐行业板块
func getFavorSectors(xiYong string) []string {
	sectorMap := map[string][]string{
		"木": {"农林牧渔", "医药健康", "家具建材", "文化传媒", "教育培训", "纸业印刷"},
		"火": {"电子科技", "能源电力", "光伏新能源", "通信设备", "计算机软件", "芯片半导体"},
		"土": {"房地产", "建筑工程", "矿产资源", "农业化肥", "陶瓷建材", "基础设施"},
		"金": {"金融证券", "银行保险", "钢铁有色金属", "机械制造", "汽车零部件", "珠宝首饰"},
		"水": {"航运物流", "旅游酒店", "贸易零售", "水产渔业", "饮料食品", "冷链供应"},
	}
	if sectors, ok := sectorMap[xiYong]; ok {
		return sectors
	}
	return []string{"综合板块"}
}

// generateDescription 生成综合分析描述
func generateDescription(analysis *BaZiAnalysis, bz *BaZi) string {
	return fmt.Sprintf(
		"您的日主为%s（%s），八字%s。五行中木%d火%d土%d金%d水%d。"+
			"喜用神为%s，忌仇神为%s。当前大运%s，流年%s。"+
			"建议重点关注%s相关板块的投资机会。",
		bz.RiGan,
		TianGanWuXing[bz.RiGan],
		analysis.RiZhu,
		analysis.WuXingCount.Mu,
		analysis.WuXingCount.Huo,
		analysis.WuXingCount.Tu,
		analysis.WuXingCount.Jin,
		analysis.WuXingCount.Shui,
		analysis.XiYong,
		analysis.JiChou,
		bz.DaYun,
		bz.LiuNian,
		analysis.XiYong,
	)
}
