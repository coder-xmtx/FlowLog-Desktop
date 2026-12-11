// Package wallpaper 管理必应每日一图：抓取元数据、下载图片、文件缓存与署名。
//
// 每天一张 1920 宽的必应图片，中文与英文市场各取一份署名（版权文案与链接）。
// 图片与元数据缓存在 CacheDir()/wallpaper/ 下：<date>.jpg 与 <date>.json，
// 只保留最近 KeepDays 天。界面通过 Service 的信号显示图片、进度与署名。
package wallpaper

import "strings"

// Image 是一天的必应壁纸及其双语署名。
type Image struct {
	// Date 是图片所属日期，格式 2006-01-02（来自接口的 end_date）。
	Date string
	// URL 是必应返回的图片地址，1920 宽。
	URL string
	// CopyrightZh 是中文市场的署名文案，例如「...（© ...）」。
	CopyrightZh string
	// LinkZh 是中文署名对应的版权链接，可能为空。
	LinkZh string
	// CopyrightEn 是英文市场的署名文案。
	CopyrightEn string
	// LinkEn 是英文署名对应的版权链接，可能为空。
	LinkEn string
}

// Copyright 返回指定语言下的署名文案。
//
// 参数 language 是界面语言，以 "en" 开头（如 "en"、"en-US"）时返回英文署名，
// 其余一律返回中文署名；没有对应文案时返回空字符串。
func (image Image) Copyright(language string) string {
	if isEnglish(language) {
		return image.CopyrightEn
	}
	return image.CopyrightZh
}

// Link 返回指定语言下署名对应的版权链接。
//
// 参数 language 是界面语言，以 "en" 开头（如 "en"、"en-US"）时返回英文链接，
// 其余一律返回中文链接；没有对应链接时返回空字符串。
func (image Image) Link(language string) string {
	if isEnglish(language) {
		return image.LinkEn
	}
	return image.LinkZh
}

// isEnglish 报告界面语言是不是英文。
//
// 参数 language 是语言标签；与 shared/lang.IsEnglish 的判定保持一致：
// 以 "en" 开头的标签都算英文，例如 "en"、"en-US"。
func isEnglish(language string) bool {
	return strings.HasPrefix(language, "en")
}
