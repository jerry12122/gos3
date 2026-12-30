package s3client

import (
	"context"
	"fmt"
	"strings"
)

// List 列出儲存桶中的檔案
// 參數:
//   - prefix: 可選的前綴，空字串表示列出所有。S3 以字首比對："users/1" 也會包含 "users/10/..."，
//     只要列出該目錄時請以 "/" 結尾，例如: "users/1/"
//   - maxKeys: 最大返回數量，預設為 1000，超過 1000 時會自動分頁查詢
//
// 返回:
//   - *ListResult: 列表結果
//   - error: 錯誤
func (c *Client) List(prefix string, maxKeys int32) (*ListResult, error) {
	// 清理前綴路徑
	isDir := strings.HasSuffix(prefix, "/")
	prefix = strings.Trim(prefix, "/")

	// 保留使用者指定的結尾斜線，避免列出名稱開頭相同的其他目錄
	searchPrefix := prefix
	if isDir && prefix != "" {
		searchPrefix += "/"
	}

	// 如果 maxKeys 為 0，使用預設值
	if maxKeys <= 0 {
		maxKeys = 1000
	}

	// 使用 context.Background()，因為這是主動查詢操作
	objects, err := c.client.ListObjects(context.Background(), c.bucket, searchPrefix, maxKeys)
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
