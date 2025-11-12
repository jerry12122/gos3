package s3client

import (
	"context"
	"fmt"
	"strings"
)

// List 列出儲存桶中的檔案
// 參數:
//   - prefix: 可選的前綴（目錄路徑），例如: "images/2024" 或 "documents"，空字串表示列出所有
//   - maxKeys: 最大返回數量，預設為 1000
//
// 返回:
//   - *ListResult: 列表結果
//   - error: 錯誤
func (c *Client) List(prefix string, maxKeys int32) (*ListResult, error) {
	// 清理前綴路徑
	prefix = strings.Trim(prefix, "/")

	// 如果 maxKeys 為 0，使用預設值
	if maxKeys <= 0 {
		maxKeys = 1000
	}

	// 使用 context.Background()，因為這是主動查詢操作
	objects, err := c.client.ListObjects(context.Background(), c.bucket, prefix, maxKeys)
	if err != nil {
		return nil, fmt.Errorf("列出檔案失敗: %w", err)
	}

	// 轉換為 FileInfo
	fileInfos := make([]FileInfo, 0, len(objects))
	for _, obj := range objects {
		fileInfo := FileInfo{
			Key:           obj.Key,
			Size:          obj.Size,
			SizeFormatted: formatFileSize(obj.Size),
			LastModified:  obj.LastModified,
			ETag:          obj.ETag,
		}

		// 生成檔案存取 URL
		fileInfo.URL = c.buildFileURL(obj.Key)
		fileInfos = append(fileInfos, fileInfo)
	}

	return &ListResult{
		Objects: fileInfos,
		Total:   len(fileInfos),
		Prefix:  prefix,
	}, nil
}

// formatFileSize 格式化檔案大小
func formatFileSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

