package data

import "github.com/go-kratos/beer-shop/internal/biz"

const imageBase = "?auto=format&fit=crop&w=1200&q=80"

func seedProducts() []*biz.Product {
	images := []string{
		"https://images.unsplash.com/photo-1608270586620-248524c67de9" + imageBase,
		"https://images.unsplash.com/photo-1535958636474-b021ee887b13" + imageBase,
		"https://images.unsplash.com/photo-1571613316887-6f8d5cbf7ef7" + imageBase,
		"https://images.unsplash.com/photo-1566633806327-68e152aaf26d" + imageBase,
		"https://images.unsplash.com/photo-1510812431401-41d2bd2722f3" + imageBase,
		"https://images.unsplash.com/photo-1436076863939-06870fe779c2" + imageBase,
		"https://images.unsplash.com/photo-1558642891-54be180ea339" + imageBase,
		"https://images.unsplash.com/photo-1575367439058-6096bb9cf5e2" + imageBase,
	}
	return []*biz.Product{
		{SKU: "WUDU-IPA", Name: "雾都西海岸 IPA", Slug: "wudu-west-coast-ipa", Subtitle: "柑橘与松针香气，清冽苦感如山城江风", Description: "精选柑橘调酒花，入口先尝到葡萄柚与热带水果香气，随后是干净的松针苦度。酒体干爽，适合搭配火锅、烤肉与麻辣小吃。", Story: "在雾气升起的嘉陵江畔，酿酒师用明快酒花记录山城的直爽。每一批都小罐发酵、低温熟成，让鲜明香气保持到开瓶一刻。", Style: "IPA", Origin: "中国 · 重庆", ABV: 6.5, IBU: 65, VolumeML: 500, PriceCents: 3200, CompareAtPriceCents: 3800, Stock: 120, ImageURL: images[0], GalleryURLs: []string{images[0], images[1]}, Featured: true, Status: biz.ProductActive, Rating: 4.8},
		{SKU: "JIANGNAN-OSMANTHUS", Name: "江南桂花小麦", Slug: "jiangnan-osmanthus-wheat", Subtitle: "柔润麦香缀以桂花，轻盈顺滑不甜腻", Description: "小麦麦芽带来柔软面包香与细腻泡沫，少量桂花营造清雅花香。酒精度适中，收口干净，是初次接触精酿的理想选择。", Story: "灵感来自雨后青石巷里的桂花香。我们不追求浓烈甜味，而以克制投花保留花香层次，让江南的温婉藏进一杯金色酒液。", Style: "小麦啤酒", Origin: "中国 · 杭州", ABV: 4.8, IBU: 18, VolumeML: 500, PriceCents: 2600, CompareAtPriceCents: 3000, Stock: 160, ImageURL: images[1], GalleryURLs: []string{images[1], images[2]}, Featured: true, Status: biz.ProductActive, Rating: 4.7},
		{SKU: "XISHAN-AMBER", Name: "西山琥珀艾尔", Slug: "xishan-amber-ale", Subtitle: "焦糖麦芽与烤面包香，温暖平衡", Description: "琥珀色酒体散发焦糖、坚果与烤面包气息，酒花苦度柔和。麦芽甜味与干爽回味平衡，适合慢饮及搭配酱香菜肴。", Story: "秋日西山的层林与夕照，是这款琥珀艾尔的颜色来源。多种烘焙麦芽分段糖化，呈现饱满却不厚重的秋日风味。", Style: "琥珀艾尔", Origin: "中国 · 苏州", ABV: 5.4, IBU: 28, VolumeML: 500, PriceCents: 2800, CompareAtPriceCents: 3200, Stock: 90, ImageURL: images[2], GalleryURLs: []string{images[2], images[3]}, Featured: false, Status: biz.ProductActive, Rating: 4.5},
		{SKU: "HARBOR-PORTER", Name: "海港咖啡波特", Slug: "harbor-coffee-porter", Subtitle: "冷萃咖啡、可可与烘烤麦芽交织", Description: "深棕酒体带咖啡、黑巧克力与轻微烟熏香，口感丝滑，苦甜有致。适合搭配巧克力甜点，也可作为餐后慢饮啤酒。", Story: "老港口的夜班工人常以咖啡暖胃。酿酒师与本地烘焙坊合作，将冷萃咖啡融入经典波特，让两种烘焙工艺在杯中对谈。", Style: "波特", Origin: "中国 · 上海", ABV: 5.8, IBU: 35, VolumeML: 500, PriceCents: 3400, CompareAtPriceCents: 3900, Stock: 72, ImageURL: images[3], GalleryURLs: []string{images[3], images[4]}, Featured: true, Status: biz.ProductActive, Rating: 4.9},
		{SKU: "MISTY-PILSNER", Name: "云雾皮尔森", Slug: "misty-pilsner", Subtitle: "清脆酒花与饼干麦芽，冰饮格外畅快", Description: "浅金酒色与绵密白泡，带有青草、花香和淡淡饼干味。苦味清亮，气泡细密，经过充分拉格熟成，口感格外干净。", Story: "为找到简单中的细节，我们坚持长时间低温熟成，不依赖辅料制造刺激。云雾散开后，留下的就是麦芽、酒花与时间的本味。", Style: "皮尔森", Origin: "中国 · 青岛", ABV: 4.9, IBU: 32, VolumeML: 500, PriceCents: 2400, CompareAtPriceCents: 2800, Stock: 200, ImageURL: images[4], GalleryURLs: []string{images[4], images[5]}, Featured: false, Status: biz.ProductActive, Rating: 4.6},
		{SKU: "PEACH-SOUR", Name: "白桃酸艾尔", Slug: "white-peach-sour-ale", Subtitle: "鲜活白桃与柔和乳酸，酸甜清爽", Description: "以轻盈艾尔为基底加入白桃果香，乳酸酸度明亮而不过尖。香气像刚切开的成熟桃子，尾韵短促清爽，适合冰镇饮用。", Story: "夏日果园是我们寻找平衡的起点。果肉风味与发酵酸度反复调试，只为留住白桃的清新，而非制作一杯甜腻饮料。", Style: "酸艾尔", Origin: "中国 · 成都", ABV: 4.5, IBU: 10, VolumeML: 330, PriceCents: 3000, CompareAtPriceCents: 3500, Stock: 85, ImageURL: images[5], GalleryURLs: []string{images[5], images[6]}, Featured: true, Status: biz.ProductActive, Rating: 4.7},
		{SKU: "SNOW-STOUT", Name: "雪山燕麦世涛", Slug: "snow-mountain-oatmeal-stout", Subtitle: "燕麦柔滑，黑巧与太妃糖层次悠长", Description: "燕麦赋予圆润口感，深度烘焙麦芽带来黑巧克力、咖啡与太妃糖风味。酒体饱满而顺滑，苦味克制，余韵温暖。", Story: "雪山脚下的漫长冬夜需要一杯有厚度的啤酒。燕麦与多种深色麦芽在低温发酵后缓慢融合，成就柔软又深邃的口感。", Style: "世涛", Origin: "中国 · 昆明", ABV: 6.2, IBU: 40, VolumeML: 500, PriceCents: 3600, CompareAtPriceCents: 4200, Stock: 64, ImageURL: images[6], GalleryURLs: []string{images[6], images[7]}, Featured: false, Status: biz.ProductActive, Rating: 4.8},
		{SKU: "BAMBOO-PALE", Name: "青竹淡色艾尔", Slug: "bamboo-pale-ale", Subtitle: "青柚、花草与清爽麦芽，日常易饮", Description: "淡色麦芽衬托青柚与花草酒花香气，苦味温和，酒体轻盈。风味清晰而不张扬，适合野餐、聚会及日常佐餐。", Story: "一片竹林的清爽气息启发了这款日常艾尔。我们降低酒体厚度，保留新鲜酒花的青柚香，让每一口都轻松但有辨识度。", Style: "淡色艾尔", Origin: "中国 · 南京", ABV: 5.0, IBU: 30, VolumeML: 500, PriceCents: 2500, CompareAtPriceCents: 2900, Stock: 140, ImageURL: images[7], GalleryURLs: []string{images[7], images[0]}, Featured: false, Status: biz.ProductActive, Rating: 4.4},
	}
}
