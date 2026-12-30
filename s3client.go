package s3client

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jerry12122/gos3/internal"
)

// Config S3 配置（相容 MinIO）
type Config struct {
	// S3 服務端點位址，例如: "s3.amazonaws.com" 或 "localhost:9000" (MinIO)
	Endpoint string
	// AWS 區域，例如: "us-east-1"
	Region string
	// 儲存桶名稱
	Bucket string
	// 存取金鑰（AWS Access Key ID 或 MinIO Access Key）
	AccessKey string
	// 秘密金鑰（AWS Secret Access Key 或 MinIO Secret Key）
	Secret string
	// 是否使用 SSL/TLS
	UseSSL bool
	// 自訂公開 URL 前綴（可選），用於隱藏 bucket 或使用 CDN
	// 例如: "https://cdn.example.com" 或 "https://example.com/files"
	// 如果為空，則使用預設格式: "{protocol}://{endpoint}/{bucket}/{path}"
	BaseURL string
}

// Client S3 客戶端結構體（主結構體）
type Client struct {
	client   internal.S3ClientInterface
	bucket   string
	endpoint string
	useSSL   bool
	baseURL  string // 自訂公開 URL 前綴
}

// New 建立並初始化 Client 實例
// 參數:
//   - cfg: S3 配置資訊（相容 MinIO）
//
// 返回:
//   - *Client: Client 實例
//   - error: 初始化錯誤
func New(cfg *Config) (*Client, error) {
	if cfg == nil {
		return nil, errors.New("缺少 S3 配置")
	}
	if cfg.Endpoint == "" || cfg.Bucket == "" {
		return nil, errors.New("缺少 Endpoint 或 Bucket 設定")
	}
	if strings.Contains(cfg.Endpoint, "://") {
		return nil, errors.New("無效的 Endpoint：不可包含 http:// 或 https://，請改用 UseSSL 設定")
	}

	// 轉換配置為 internal 配置
	internalCfg := &internal.Config{
		Endpoint:  cfg.Endpoint,
		Region:    cfg.Region,
		Bucket:    cfg.Bucket,
		AccessKey: cfg.AccessKey,
		Secret:    cfg.Secret,
		UseSSL:    cfg.UseSSL,
		BaseURL:   cfg.BaseURL,
	}

	client, err := internal.NewS3Client(internalCfg)
	if err != nil {
		return nil, fmt.Errorf("建立 S3 客戶端失敗: %w", err)
	}

	return &Client{
		client:   client,
		bucket:   cfg.Bucket,
		endpoint: cfg.Endpoint,
		useSSL:   cfg.UseSSL,
		baseURL:  cfg.BaseURL,
	}, nil
}

// UploadResult 單個檔案上傳結果
type UploadResult struct {
	URL          string // 檔案存取 URL
	OriginalName string // 原始檔案名稱
	FileName     string // 上傳後的檔案名稱（UUID）
	Success      bool   // 是否上傳成功
	Error        string // 錯誤訊息（如果失敗）
}

// UploadMultipleResult 多檔案上傳結果
type UploadMultipleResult struct {
	Results []UploadResult // 每個檔案的上傳結果
	Total   int            // 總檔案數
	Success int            // 成功上傳的檔案數
	Failed  int            // 失敗的檔案數
}

// ListResult 列表結果
type ListResult struct {
	Objects []FileInfo // 檔案列表
	Total   int        // 總檔案數
	Prefix  string     // 查詢前綴（目錄路徑）
}

// FileInfo 檔案資訊
type FileInfo struct {
	Key           string // 物件鍵（路徑）
	URL           string // 檔案存取 URL
	Size          int64  // 檔案大小（位元組）
	SizeFormatted string // 格式化後的檔案大小
	LastModified  string // 最後修改時間
	ETag          string // ETag
}

// DeleteResult 單個檔案刪除結果
type DeleteResult struct {
	URL     string // 檔案 URL
	Key     string // 物件鍵（路徑）
	Success bool   // 是否刪除成功
	Error   string // 錯誤訊息（如果失敗）
}

// DeleteMultipleResult 多檔案刪除結果
type DeleteMultipleResult struct {
	Results []DeleteResult // 每個檔案的刪除結果
	Total   int            // 總檔案數
	Success int            // 成功刪除的檔案數
	Failed  int            // 失敗的檔案數
}

// ObjectInfo 物件資訊（internal 包的類型別名，保留以維持向後兼容）
//
// Deprecated: 請改用 List 回傳的 FileInfo。
type ObjectInfo = internal.ObjectInfo
