package handler

import (
	"net/url"
	"strings"
)

// NormalizeURL 规范化URL，自动补全协议
// 支持以下格式：
// - www.baidu.com -> https://www.baidu.com
// - baidu.com -> https://baidu.com
// - http://baidu.com -> http://baidu.com (保持原样)
// - https://baidu.com -> https://baidu.com (保持原样)
func NormalizeURL(rawURL string) (string, error) {
	// 移除前后空格
	rawURL = strings.TrimSpace(rawURL)
	
	// 如果已经包含协议，直接验证
	if strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") {
		_, err := url.Parse(rawURL)
		if err != nil {
			return "", err
		}
		return rawURL, nil
	}
	
	// 补全协议（默认使用https）
	normalized := "https://" + rawURL
	
	// 验证补全后的URL
	_, err := url.Parse(normalized)
	if err != nil {
		return "", err
	}
	
	return normalized, nil
}
