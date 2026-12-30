package s3client

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

// buildFileURL 建構檔案存取 URL
// 如果配置了 BaseURL，則使用自訂 URL；否則使用預設格式
func (c *Client) buildFileURL(objectKey string) string {
	objectKey = escapeKey(objectKey)

	// 如果配置了自訂 BaseURL，直接使用
	if c.baseURL != "" {
		// 清理 BaseURL 的尾隨斜杠
		baseURL := strings.TrimRight(c.baseURL, "/")
		return fmt.Sprintf("%s/%s", baseURL, objectKey)
	}

	// 使用預設格式: {protocol}://{endpoint}/{bucket}/{path}
	protocol := "http"
	if c.useSSL {
		protocol = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", protocol, c.endpoint, c.bucket, objectKey)
}

// escapeKey 將物件鍵編碼為可放進 URL 的路徑，保留 "/"
func escapeKey(key string) string {
	escaped := (&url.URL{Path: key}).EscapedPath()
	// AWS S3 會把路徑中的 "+" 當成空格，因此必須另外編碼
	return strings.ReplaceAll(escaped, "+", "%2B")
}

// unescapeKey 將 URL 路徑還原為物件鍵
func unescapeKey(escaped string) (string, error) {
	// S3 刪除不存在的物件也會回傳成功，因此寧可報錯，也不要用錯誤的鍵去刪除
	if strings.ContainsAny(escaped, "?#") {
		return "", fmt.Errorf("URL 不可包含查詢參數或片段（? 或 #）")
	}
	key, err := url.PathUnescape(escaped)
	if err != nil {
		// v1.0.0 產生的 URL 沒有編碼，鍵中可能有單獨的 "%"，此時視為原始鍵
		return escaped, nil
	}
	return key, nil
}

// buildObjectKey 建構物件鍵（路徑）
// 處理目錄路徑的前導和尾隨斜杠，確保路徑格式正確
func (c *Client) buildObjectKey(dir, fileName string) string {
	// 清理目錄路徑：移除前導和尾隨斜杠
	dir = strings.Trim(dir, "/")

	// 如果目錄為空，直接返回檔案名稱
	if dir == "" {
		return fileName
	}

	// 使用 path.Join 組合路徑，確保格式正確
	return path.Join(dir, fileName)
}

// extractKeyFromURL 從 URL 中提取 object key
func (c *Client) extractKeyFromURL(fileURL string) (string, error) {
	// 如果配置了 BaseURL，從 URL 中移除 BaseURL 前綴
	if c.baseURL != "" {
		baseURL := strings.TrimRight(c.baseURL, "/")
		if strings.HasPrefix(fileURL, baseURL+"/") {
			// 移除 BaseURL 前綴，得到 object key
			return unescapeKey(strings.TrimPrefix(fileURL, baseURL+"/"))
		}
		// 如果 URL 不匹配 BaseURL，嘗試直接使用路徑部分
	}

	// 使用預設格式: {protocol}://{endpoint}/{bucket}/{key}
	// 需要解析 URL 並提取 key 部分
	protocol := "http"
	if c.useSSL {
		protocol = "https"
	}
	expectedPrefix := fmt.Sprintf("%s://%s/%s/", protocol, c.endpoint, c.bucket)

	if strings.HasPrefix(fileURL, expectedPrefix) {
		return unescapeKey(strings.TrimPrefix(fileURL, expectedPrefix))
	}

	return "", fmt.Errorf("無法從 URL 中提取物件鍵: URL 格式不匹配")
}
