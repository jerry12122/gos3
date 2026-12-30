package s3client

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// defaultFormField 未指定表單欄位名稱時的預設值
const defaultFormField = "file"

// Upload 上傳檔案到 S3（相容 MinIO）
// 參數:
//   - ctx: Fiber 上下文
//   - formFieldName: 表單欄位名稱，空字串表示使用預設值 "file"
//   - dir: 可選的目錄路徑，例如: "images/2024" 或 "documents"，空字串表示根目錄
//
// 返回:
//   - string: 檔案存取 URL
//   - error: 上傳錯誤
func (c *Client) Upload(ctx *fiber.Ctx, formFieldName string, dir string) (string, error) {
	if formFieldName == "" {
		formFieldName = defaultFormField
	}

	// 從 Fiber 上下文接收檔案（multipart form data）
	file, err := ctx.FormFile(formFieldName)
	if err != nil {
		return "", fmt.Errorf("無法取得上傳的檔案: %w", err)
	}

	// 產生唯一檔案名稱（UUID + 副檔名）
	originalName := file.Filename
	ext := filepath.Ext(originalName)
	uuidFileName := uuid.New().String() + ext

	// 組合完整路徑（目錄 + 檔案名稱）
	objectKey := c.buildObjectKey(dir, uuidFileName)

	// 開啟檔案串流
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("無法開啟檔案串流: %w", err)
	}
	defer src.Close()

	// 取得 Content-Type
	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// 建構 S3 PutObject 請求並執行上傳
	// UserContext 預設不會逾時或取消，需要時請先在 handler 呼叫 ctx.SetUserContext
	reqCtx := ctx.UserContext()
	if err := c.client.PutObject(reqCtx, c.bucket, objectKey, src, contentType); err != nil {
		return "", fmt.Errorf("上傳到 S3 失敗: %w", err)
	}

	// 產生並返回檔案存取 URL
	fileURL := c.buildFileURL(objectKey)
	return fileURL, nil
}

// UploadMultiple 上傳多個檔案到 S3（相容 MinIO）
// 參數:
//   - ctx: Fiber 上下文
//   - formFieldName: 表單欄位名稱，空字串表示使用預設值 "file"
//   - dir: 可選的目錄路徑，例如: "images/2024" 或 "documents"，空字串表示根目錄
//
// 返回:
//   - *UploadMultipleResult: 多檔案上傳結果
//   - error: 整體錯誤（僅在所有檔案都失敗時返回）
func (c *Client) UploadMultiple(ctx *fiber.Ctx, formFieldName string, dir string) (*UploadMultipleResult, error) {
	if formFieldName == "" {
		formFieldName = defaultFormField
	}

	// 從 Fiber 上下文接收多個檔案（multipart form data）
	form, err := ctx.MultipartForm()
	if err != nil {
		return nil, fmt.Errorf("無法取得表單資料: %w", err)
	}

	files := form.File[formFieldName]
	if len(files) == 0 {
		return nil, fmt.Errorf("未找到上傳的檔案")
	}

	result := &UploadMultipleResult{
		Results: make([]UploadResult, 0, len(files)),
		Total:   len(files),
		Success: 0,
		Failed:  0,
	}

	reqCtx := ctx.UserContext()

	// 逐一上傳每個檔案
	for _, file := range files {
		uploadResult := c.uploadSingleFile(reqCtx, file, dir)
		result.Results = append(result.Results, uploadResult)

		if uploadResult.Success {
			result.Success++
		} else {
			result.Failed++
		}
	}

	// 如果所有檔案都失敗，返回錯誤
	if result.Success == 0 {
		return result, fmt.Errorf("所有檔案上傳失敗")
	}

	return result, nil
}

// uploadSingleFile 上傳單個檔案（內部方法）
func (c *Client) uploadSingleFile(reqCtx context.Context, file *multipart.FileHeader, dir string) UploadResult {
	result := UploadResult{
		OriginalName: file.Filename,
		Success:      false,
	}

	// 產生唯一檔案名稱（UUID + 副檔名）
	ext := filepath.Ext(file.Filename)
	uuidFileName := uuid.New().String() + ext
	result.FileName = uuidFileName

	// 組合完整路徑（目錄 + 檔案名稱）
	objectKey := c.buildObjectKey(dir, uuidFileName)

	// 開啟檔案串流
	src, err := file.Open()
	if err != nil {
		result.Error = fmt.Sprintf("無法開啟檔案串流: %v", err)
		return result
	}
	defer src.Close()

	// 取得 Content-Type
	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// 建構 S3 PutObject 請求並執行上傳
	if err := c.client.PutObject(reqCtx, c.bucket, objectKey, src, contentType); err != nil {
		result.Error = fmt.Sprintf("上傳到 S3 失敗: %v", err)
		return result
	}

	// 產生並返回檔案存取 URL
	result.URL = c.buildFileURL(objectKey)
	result.Success = true
	return result
}
