package s3client

import (
	"context"
	"fmt"
)

// DeleteByURL 根據 URL 刪除檔案（支援多個 URL）
// 參數:
//   - urls: 檔案 URL 列表，不可包含查詢參數（例如 "?v=1"）或片段
//
// 返回:
//   - *DeleteMultipleResult: 刪除結果
//   - error: 整體錯誤（僅在所有檔案都失敗時返回）
//
// 注意: S3 刪除不存在的物件時也會回傳成功，因此 Success 不代表檔案原本存在。
func (c *Client) DeleteByURL(urls []string) (*DeleteMultipleResult, error) {
	if len(urls) == 0 {
		return nil, fmt.Errorf("未提供要刪除的 URL")
	}

	result := &DeleteMultipleResult{
		Results: make([]DeleteResult, 0, len(urls)),
		Total:   len(urls),
		Success: 0,
		Failed:  0,
	}

	ctx := context.Background()

	// 逐一刪除每個檔案
	for _, url := range urls {
		deleteResult := c.deleteSingleByURL(ctx, url)
		result.Results = append(result.Results, deleteResult)

		if deleteResult.Success {
			result.Success++
		} else {
			result.Failed++
		}
	}

	// 如果所有檔案都失敗，返回錯誤
	if result.Success == 0 {
		return result, fmt.Errorf("所有檔案刪除失敗")
	}

	return result, nil
}

// deleteSingleByURL 刪除單個檔案（內部方法）
func (c *Client) deleteSingleByURL(ctx context.Context, url string) DeleteResult {
	result := DeleteResult{
		URL:     url,
		Success: false,
	}

	// 從 URL 中提取 object key
	key, err := c.extractKeyFromURL(url)
	if err != nil {
		result.Error = fmt.Sprintf("無法從 URL 提取物件鍵: %v", err)
		return result
	}
	result.Key = key

	// 執行刪除
	if err := c.client.DeleteObject(ctx, c.bucket, key); err != nil {
		result.Error = fmt.Sprintf("刪除物件失敗: %v", err)
		return result
	}

	result.Success = true
	return result
}
