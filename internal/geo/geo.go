// Package geo maps proxy names to approximate places for the map preview.
// It is deliberately offline: names are matched against a small gazetteer,
// and no GeoIP lookup or network request is made.
package geo

import (
	"strings"
	"unicode"
)

// Place is an approximate city or country centroid.
type Place struct {
	Key     string
	City    string
	Country string
	Code    string
	Lat     float64
	Lon     float64
}

type entry struct {
	Place
	aliases []string
}

var cities = []entry{
	{Place{"HK", "香港", "中国香港", "HK", 22.32, 114.17}, []string{"香港", "hong kong", "hongkong", "hk", "hkg"}},
	{Place{"MO", "澳门", "中国澳门", "MO", 22.19, 113.54}, []string{"澳门", "macau", "macao"}},
	{Place{"TW-TPE", "台北", "中国台湾", "TW", 25.03, 121.56}, []string{"台北", "臺北", "taipei", "taiwan", "台湾", "臺灣", "tw"}},
	{Place{"CN-BJS", "北京", "中国", "CN", 39.90, 116.40}, []string{"北京", "beijing"}},
	{Place{"CN-SHA", "上海", "中国", "CN", 31.23, 121.47}, []string{"上海", "shanghai"}},
	{Place{"CN-CAN", "广州", "中国", "CN", 23.13, 113.26}, []string{"广州", "guangzhou", "canton"}},
	{Place{"CN-SZX", "深圳", "中国", "CN", 22.54, 114.06}, []string{"深圳", "shenzhen"}},
	{Place{"CN-CTU", "成都", "中国", "CN", 30.57, 104.07}, []string{"成都", "chengdu"}},
	{Place{"CN-HGH", "杭州", "中国", "CN", 30.27, 120.15}, []string{"杭州", "hangzhou"}},
	{Place{"JP-TYO", "东京", "日本", "JP", 35.69, 139.69}, []string{"东京", "東京", "tokyo", "日本", "japan", "jp", "jpn"}},
	{Place{"JP-OSA", "大阪", "日本", "JP", 34.69, 135.50}, []string{"大阪", "osaka"}},
	{Place{"KR-SEL", "首尔", "韩国", "KR", 37.57, 126.98}, []string{"首尔", "首爾", "seoul", "韩国", "韓國", "korea", "kr", "kor"}},
	{Place{"SG", "新加坡", "新加坡", "SG", 1.35, 103.82}, []string{"新加坡", "singapore", "sg", "sgp"}},
	{Place{"TH-BKK", "曼谷", "泰国", "TH", 13.75, 100.50}, []string{"曼谷", "bangkok", "泰国", "thailand", "th"}},
	{Place{"VN-SGN", "胡志明市", "越南", "VN", 10.82, 106.63}, []string{"胡志明", "ho chi minh", "saigon", "越南", "vietnam", "vn"}},
	{Place{"MY-KUL", "吉隆坡", "马来西亚", "MY", 3.14, 101.69}, []string{"吉隆坡", "kuala lumpur", "malaysia", "马来西亚", "my"}},
	{Place{"PH-MNL", "马尼拉", "菲律宾", "PH", 14.60, 120.98}, []string{"马尼拉", "manila", "菲律宾", "philippines", "ph"}},
	{Place{"ID-JKT", "雅加达", "印度尼西亚", "ID", -6.21, 106.85}, []string{"雅加达", "jakarta", "印尼", "印度尼西亚", "indonesia", "id"}},
	{Place{"IN-BOM", "孟买", "印度", "IN", 19.08, 72.88}, []string{"孟买", "mumbai", "印度", "india", "in"}},
	{Place{"AE-DXB", "迪拜", "阿联酋", "AE", 25.20, 55.27}, []string{"迪拜", "dubai", "阿联酋", "uae", "emirates", "ae"}},
	{Place{"TR-IST", "伊斯坦布尔", "土耳其", "TR", 41.01, 28.98}, []string{"伊斯坦布尔", "istanbul", "土耳其", "turkey", "tr"}},
	{Place{"IL-TLV", "特拉维夫", "以色列", "IL", 32.08, 34.78}, []string{"特拉维夫", "tel aviv", "以色列", "israel", "il"}},
	{Place{"SA-RUH", "利雅得", "沙特阿拉伯", "SA", 24.71, 46.72}, []string{"利雅得", "riyadh", "沙特", "saudi", "sa"}},
	{Place{"QA-DOH", "多哈", "卡塔尔", "QA", 25.29, 51.53}, []string{"多哈", "doha", "卡塔尔", "qatar", "qa"}},
	{Place{"PK-KHI", "卡拉奇", "巴基斯坦", "PK", 24.86, 67.01}, []string{"卡拉奇", "karachi", "巴基斯坦", "pakistan", "pk"}},
	{Place{"BD-DAC", "达卡", "孟加拉国", "BD", 23.81, 90.41}, []string{"达卡", "dhaka", "孟加拉", "bangladesh", "bd"}},
	{Place{"LK-CMB", "科伦坡", "斯里兰卡", "LK", 6.93, 79.86}, []string{"科伦坡", "colombo", "斯里兰卡", "sri lanka", "lk"}},
	{Place{"NP-KTM", "加德满都", "尼泊尔", "NP", 27.72, 85.32}, []string{"加德满都", "kathmandu", "尼泊尔", "nepal", "np"}},
	{Place{"MM-RGN", "仰光", "缅甸", "MM", 16.87, 96.20}, []string{"仰光", "yangon", "缅甸", "myanmar", "mm"}},
	{Place{"KH-PNH", "金边", "柬埔寨", "KH", 11.56, 104.93}, []string{"金边", "phnom penh", "柬埔寨", "cambodia", "kh"}},
	{Place{"LA-VTE", "万象", "老挝", "LA", 17.97, 102.63}, []string{"万象", "vientiane", "老挝", "laos", "la"}},
	{Place{"MN-ULN", "乌兰巴托", "蒙古", "MN", 47.89, 106.92}, []string{"乌兰巴托", "ulaanbaatar", "蒙古", "mongolia", "mn"}},
	{Place{"KZ-ALA", "阿拉木图", "哈萨克斯坦", "KZ", 43.24, 76.89}, []string{"阿拉木图", "almaty", "哈萨克", "kazakhstan", "kz"}},
	{Place{"AU-SYD", "悉尼", "澳大利亚", "AU", -33.87, 151.21}, []string{"悉尼", "sydney", "澳大利亚", "澳洲", "australia", "au"}},
	{Place{"AU-MEL", "墨尔本", "澳大利亚", "AU", -37.81, 144.96}, []string{"墨尔本", "melbourne"}},
	{Place{"NZ-AKL", "奥克兰", "新西兰", "NZ", -36.85, 174.76}, []string{"奥克兰", "auckland", "新西兰", "new zealand", "nz"}},
	{Place{"US-LAX", "洛杉矶", "美国", "US", 34.05, -118.24}, []string{"洛杉矶", "los angeles", "la", "美国西", "美西", "us west", "us-west"}},
	{Place{"US-SFO", "旧金山", "美国", "US", 37.77, -122.42}, []string{"旧金山", "san francisco", "sf", "硅谷", "silicon valley", "圣何塞", "san jose"}},
	{Place{"US-SEA", "西雅图", "美国", "US", 47.61, -122.33}, []string{"西雅图", "seattle"}},
	{Place{"US-NYC", "纽约", "美国", "US", 40.71, -74.01}, []string{"纽约", "new york", "nyc", "美国东", "美东", "us east", "us-east"}},
	{Place{"US-WAS", "华盛顿", "美国", "US", 38.91, -77.04}, []string{"华盛顿", "washington", "dc"}},
	{Place{"US-DAL", "达拉斯", "美国", "US", 32.78, -96.80}, []string{"达拉斯", "dallas", "美国中", "美中", "us central", "us-central"}},
	{Place{"US-CHI", "芝加哥", "美国", "US", 41.88, -87.63}, []string{"芝加哥", "chicago"}},
	{Place{"US-MIA", "迈阿密", "美国", "US", 25.76, -80.19}, []string{"迈阿密", "miami"}},
	{Place{"US-LAS", "拉斯维加斯", "美国", "US", 36.17, -115.14}, []string{"拉斯维加斯", "las vegas", "vegas", "维加斯"}},
	{Place{"US", "美国", "美国", "US", 39.83, -98.58}, []string{"美国", "united states", "usa", "us", "america"}},
	{Place{"CA-TOR", "多伦多", "加拿大", "CA", 43.65, -79.38}, []string{"多伦多", "toronto"}},
	{Place{"CA-YVR", "温哥华", "加拿大", "CA", 49.28, -123.12}, []string{"温哥华", "vancouver"}},
	{Place{"CA", "加拿大", "加拿大", "CA", 56.13, -106.35}, []string{"加拿大", "canada", "ca"}},
	{Place{"MX-MEX", "墨西哥城", "墨西哥", "MX", 19.43, -99.13}, []string{"墨西哥城", "mexico city", "墨西哥", "mexico", "mx"}},
	{Place{"BR-SAO", "圣保罗", "巴西", "BR", -23.55, -46.63}, []string{"圣保罗", "sao paulo", "são paulo", "巴西", "brazil", "br"}},
	{Place{"AR-BUE", "布宜诺斯艾利斯", "阿根廷", "AR", -34.60, -58.38}, []string{"布宜诺斯艾利斯", "buenos aires", "阿根廷", "argentina", "ar"}},
	{Place{"CL-SCL", "圣地亚哥", "智利", "CL", -33.45, -70.67}, []string{"圣地亚哥", "santiago", "智利", "chile", "cl"}},
	{Place{"PE-LIM", "利马", "秘鲁", "PE", -12.05, -77.04}, []string{"利马", "lima", "秘鲁", "peru", "pe"}},
	{Place{"CO-BOG", "波哥大", "哥伦比亚", "CO", 4.71, -74.07}, []string{"波哥大", "bogota", "哥伦比亚", "colombia", "co"}},
	{Place{"GB-LON", "伦敦", "英国", "GB", 51.51, -0.13}, []string{"伦敦", "london", "英国", "england", "uk", "gb"}},
	{Place{"DE-FRA", "法兰克福", "德国", "DE", 50.11, 8.68}, []string{"法兰克福", "frankfurt", "德国", "germany", "de"}},
	{Place{"FR-PAR", "巴黎", "法国", "FR", 48.86, 2.35}, []string{"巴黎", "paris", "法国", "france", "fr"}},
	{Place{"NL-AMS", "阿姆斯特丹", "荷兰", "NL", 52.37, 4.90}, []string{"阿姆斯特丹", "amsterdam", "荷兰", "netherlands", "nl"}},
	{Place{"CH-ZRH", "苏黎世", "瑞士", "CH", 47.38, 8.54}, []string{"苏黎世", "zurich", "瑞士", "switzerland", "ch"}},
	{Place{"SE-STO", "斯德哥尔摩", "瑞典", "SE", 59.33, 18.07}, []string{"斯德哥尔摩", "stockholm", "瑞典", "sweden", "se"}},
	{Place{"NO-OSL", "奥斯陆", "挪威", "NO", 59.91, 10.75}, []string{"奥斯陆", "oslo", "挪威", "norway", "no"}},
	{Place{"DK-CPH", "哥本哈根", "丹麦", "DK", 55.68, 12.57}, []string{"哥本哈根", "copenhagen", "丹麦", "denmark", "dk"}},
	{Place{"FI-HEL", "赫尔辛基", "芬兰", "FI", 60.17, 24.94}, []string{"赫尔辛基", "helsinki", "芬兰", "finland", "fi"}},
	{Place{"IE-DUB", "都柏林", "爱尔兰", "IE", 53.35, -6.26}, []string{"都柏林", "dublin", "爱尔兰", "ireland", "ie"}},
	{Place{"PL-WAW", "华沙", "波兰", "PL", 52.23, 21.01}, []string{"华沙", "warsaw", "波兰", "poland", "pl"}},
	{Place{"IT-MIL", "米兰", "意大利", "IT", 45.46, 9.19}, []string{"米兰", "milan", "意大利", "italy", "it"}},
	{Place{"ES-MAD", "马德里", "西班牙", "ES", 40.42, -3.70}, []string{"马德里", "madrid", "西班牙", "spain", "es"}},
	{Place{"PT-LIS", "里斯本", "葡萄牙", "PT", 38.72, -9.14}, []string{"里斯本", "lisbon", "葡萄牙", "portugal", "pt"}},
	{Place{"AT-VIE", "维也纳", "奥地利", "AT", 48.21, 16.37}, []string{"维也纳", "vienna", "奥地利", "austria", "at"}},
	{Place{"BE-BRU", "布鲁塞尔", "比利时", "BE", 50.85, 4.35}, []string{"布鲁塞尔", "brussels", "比利时", "belgium", "be"}},
	{Place{"CZ-PRG", "布拉格", "捷克", "CZ", 50.08, 14.44}, []string{"布拉格", "prague", "捷克", "czech", "cz"}},
	{Place{"UA-KBP", "基辅", "乌克兰", "UA", 50.45, 30.52}, []string{"基辅", "kyiv", "kiev", "乌克兰", "ukraine", "ua"}},
	{Place{"RU-MOW", "莫斯科", "俄罗斯", "RU", 55.76, 37.62}, []string{"莫斯科", "moscow", "俄罗斯", "russia", "ru"}},
	{Place{"ZA-JNB", "约翰内斯堡", "南非", "ZA", -26.20, 28.05}, []string{"约翰内斯堡", "johannesburg", "南非", "south africa", "za"}},
	{Place{"EG-CAI", "开罗", "埃及", "EG", 30.04, 31.24}, []string{"开罗", "cairo", "埃及", "egypt", "eg"}},
	{Place{"NG-LOS", "拉各斯", "尼日利亚", "NG", 6.52, 3.38}, []string{"拉各斯", "lagos", "尼日利亚", "nigeria", "ng"}},
	{Place{"KE-NBO", "内罗毕", "肯尼亚", "KE", -1.29, 36.82}, []string{"内罗毕", "nairobi", "肯尼亚", "kenya", "ke"}},
	{Place{"MA-CAS", "卡萨布兰卡", "摩洛哥", "MA", 33.57, -7.59}, []string{"卡萨布兰卡", "casablanca", "摩洛哥", "morocco", "ma"}},
}

// Locate finds the most specific place named in a proxy name.
func Locate(name string) (Place, bool) {
	s := normalize(name)
	if s == "" {
		return Place{}, false
	}
	// City-level aliases first: a name may contain "美国" and "洛杉矶".
	for _, e := range cities {
		if e.Key == "US" || e.Key == "CA" {
			continue
		}
		if containsAny(s, e.aliases) {
			return e.Place, true
		}
	}
	for _, e := range cities {
		if containsAny(s, e.aliases) {
			return e.Place, true
		}
	}
	return Place{}, false
}

// IsSynthetic reports names that are not real proxy locations.
func IsSynthetic(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "direct", "reject", "global", "pass", "block", "dns", "广告拦截", "全球直连", "全球拦截", "漏网之鱼":
		return true
	}
	return false
}

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if unicode.Is(unicode.Cf, r) || unicode.Is(unicode.So, r) && r > 0x1F000 {
			// Drop emoji flags and invisible formatting characters.
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func containsAny(s string, aliases []string) bool {
	for _, a := range aliases {
		if a == "" {
			continue
		}
		if len(a) <= 3 && isASCII(a) {
			if hasToken(s, a) {
				return true
			}
			continue
		}
		if strings.Contains(s, a) {
			return true
		}
	}
	return false
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// hasToken matches short codes such as hk, jp and us only as whole words
// (HK-01, us west), never inside another word.
func hasToken(s, token string) bool {
	for i := 0; i+len(token) <= len(s); i++ {
		if s[i:i+len(token)] != token {
			continue
		}
		before := i == 0 || !isAlphaNum(s[i-1])
		after := i+len(token) == len(s) || !isAlphaNum(s[i+len(token)])
		if before && after {
			return true
		}
	}
	return false
}

func isAlphaNum(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= '0' && b <= '9'
}
