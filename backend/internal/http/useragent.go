package httpapi

import "strings"

// Order matters: most browsers also claim to be Chrome or Safari, phones to be Linux or Mac.
var (
	browsers = [][2]string{
		{"Edg", "Edge"}, {"OPR/", "Opera"}, {"SamsungBrowser/", "Samsung Internet"}, {"Firefox/", "Firefox"}, {"FxiOS/", "Firefox"},
		{"CriOS/", "Chrome"}, {"Chrome/", "Chrome"}, {"Safari/", "Safari"}, {"AppleWebKit/", "Safari"},
	}
	platforms = [][2]string{
		{"iPhone", "iPhone"}, {"iPad", "iPad"}, {"Android", "Android"}, {"Windows", "Windows"}, {"CrOS", "ChromeOS"},
		{"Macintosh", "Mac"}, {"Linux", "Linux"},
	}
)

const agentSeparator = " on "

// shortUserAgent reduces a User-Agent header to something like "Safari on iPhone". Unknown
// parts are left empty.
func shortUserAgent(header string) string {
	find := func(names [][2]string) string {
		for _, n := range names {
			if strings.Contains(header, n[0]) {
				return n[1]
			}
		}
		return ""
	}
	browser, platform := find(browsers), find(platforms)
	if browser == "" && platform == "" {
		return ""
	}
	return browser + agentSeparator + platform
}
