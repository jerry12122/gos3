package internal

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ObjectInfo 物件資訊（內部使用）
type ObjectInfo struct {
	Key          string // 物件鍵（路徑）
	Size         int64  // 檔案大小（位元組）
	LastModified string // 最後修改時間
	ETag         string // ETag
}

// Config S3 配置（內部使用）
type Config struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	Secret    string
	UseSSL    bool
	BaseURL   string
}

// S3ClientInterface S3 客戶端介面（內部使用）
type S3ClientInterface interface {
	PutObject(ctx context.Context, bucket, key string, body io.Reader, contentType string) error
	ListObjects(ctx context.Context, bucket, prefix string, maxKeys int32) ([]ObjectInfo, error)
	DeleteObject(ctx context.Context, bucket, key string) error
}

// S3ClientImpl S3 客戶端實作
type S3ClientImpl struct {
	client *s3.Client
}

// NewS3Client 建立 S3 客戶端（相容 MinIO，內部使用）
func NewS3Client(cfg *Config) (S3ClientInterface, error) {
	protocol := "http"
	if cfg.UseSSL {
		protocol = "https"
	}
	endpoint := fmt.Sprintf("%s://%s", protocol, cfg.Endpoint)

	// 新版端點解析要求必須有區域，MinIO 的預設區域為 us-east-1
	region := cfg.Region
	if region == "" {
		region = "us-east-1"
	}

	// 配置存取憑證和區域
	awsCfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.AccessKey,
			cfg.Secret,
			"",
		)),
		config.WithRegion(region),
	)
	if err != nil {
		return nil, fmt.Errorf("載入 AWS 配置失敗: %w", err)
	}

	// 初始化 AWS S3 客戶端
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true // MinIO 需要路徑樣式
	})

	return &S3ClientImpl{
		client: client,
	}, nil
}

// PutObject 上傳物件到 S3
// 使用 context 支援請求取消和超時控制
func (c *S3ClientImpl) PutObject(ctx context.Context, bucket, key string, body io.Reader, contentType string) error {
	putObjectInput := &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	}

	_, err := c.client.PutObject(ctx, putObjectInput)
	if err != nil {
		return fmt.Errorf("上傳物件失敗: %w", err)
	}

	return nil
}

// maxKeysPerPage S3 單次查詢的數量上限
const maxKeysPerPage = 1000

// ListObjects 列出 S3 儲存桶中的物件，最多 maxKeys 個，必要時自動分頁
func (c *S3ClientImpl) ListObjects(ctx context.Context, bucket, prefix string, maxKeys int32) ([]ObjectInfo, error) {
	listInput := &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(prefix),
	}

	objects := []ObjectInfo{}
	for remaining := maxKeys; remaining > 0; {
		listInput.MaxKeys = aws.Int32(min(remaining, maxKeysPerPage))

		result, err := c.client.ListObjectsV2(ctx, listInput)
		if err != nil {
			return nil, fmt.Errorf("列出物件失敗: %w", err)
		}

		for _, obj := range result.Contents {
			objects = append(objects, ObjectInfo{
				Key:          aws.ToString(obj.Key),
				Size:         aws.ToInt64(obj.Size),
				LastModified: formatTime(obj.LastModified),
				ETag:         aws.ToString(obj.ETag),
			})
		}
		remaining -= int32(len(result.Contents))

		if !aws.ToBool(result.IsTruncated) || aws.ToString(result.NextContinuationToken) == "" {
			break
		}
		listInput.ContinuationToken = result.NextContinuationToken
	}

	return objects, nil
}

// formatTime 格式化時間，服務未回傳時間時返回空字串
func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// DeleteObject 刪除 S3 儲存桶中的物件
func (c *S3ClientImpl) DeleteObject(ctx context.Context, bucket, key string) error {
	deleteInput := &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}

	_, err := c.client.DeleteObject(ctx, deleteInput)
	if err != nil {
		return fmt.Errorf("刪除物件失敗: %w", err)
	}

	return nil
}
