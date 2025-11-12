package s3client

import (
	"fmt"
	"path"
	"strings"
)

// buildFileURL 建構檔案存取 URL
// 如果配置了 BaseURL，則使用自訂 URL；否則使用預設格式
func (c *Client) buildFileURL(objectKey string) string {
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
func (c *Client) extractKeyFromURL(url string) (string, error) {
	// 如果配置了 BaseURL，從 URL 中移除 BaseURL 前綴
	if c.baseURL != "" {
		baseURL := strings.TrimRight(c.baseURL, "/")
		if strings.HasPrefix(url, baseURL+"/") {
			// 移除 BaseURL 前綴，得到 object key
			key := strings.TrimPrefix(url, baseURL+"/")
			return key, nil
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

	if strings.HasPrefix(url, expectedPrefix) {
		key := strings.TrimPrefix(url, expectedPrefix)
		return key, nil
	}

	return "", fmt.Errorf("無法從 URL 中提取物件鍵: URL 格式不匹配")
}

