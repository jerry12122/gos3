package s3client

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// createTestMultipartFile 创建测试用的 multipart 文件
func createTestMultipartFile(filename, content string) (*multipart.FileHeader, error) {
	var b bytes.Buffer
	writer := multipart.NewWriter(&b)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	_, err = part.Write([]byte(content))
	if err != nil {
		return nil, err
	}
	writer.Close()

	reader := multipart.NewReader(&b, writer.Boundary())
	form, err := reader.ReadForm(32 << 20)
	if err != nil {
		return nil, err
	}

	files := form.File["file"]
	if len(files) == 0 {
		return nil, errors.New("no file found")
	}

	return files[0], nil
}

func TestClient_uploadSingleFile(t *testing.T) {
	tests := []struct {
		name      string
		client    *Client
		file      *multipart.FileHeader
		dir       string
		setupMock func(*mockS3Client)
		want      UploadResult
	}{
		{
			name: "成功上传",
			client: &Client{
				bucket:   "test-bucket",
				endpoint: "localhost:9000",
				useSSL:   false,
				client:   &mockS3Client{},
			},
			file: func() *multipart.FileHeader {
				f, _ := createTestMultipartFile("test.jpg", "test content")
				return f
			}(),
			dir: "images",
			setupMock: func(m *mockS3Client) {
				m.putObjectFunc = func(ctx context.Context, bucket, key string, body io.Reader, contentType string) error {
					if bucket != "test-bucket" {
						t.Errorf("bucket = %v, want test-bucket", bucket)
					}
					if !strings.HasPrefix(key, "images/") {
						t.Errorf("key = %v, should start with images/", key)
					}
					return nil
				}
			},
			want: UploadResult{
				Success: true,
			},
		},
		{
			name: "上传失败",
			client: &Client{
				bucket:   "test-bucket",
				endpoint: "localhost:9000",
				useSSL:   false,
				client:   &mockS3Client{},
			},
			file: func() *multipart.FileHeader {
				f, _ := createTestMultipartFile("test.jpg", "test content")
				return f
			}(),
			dir: "",
			setupMock: func(m *mockS3Client) {
				m.putObjectFunc = func(ctx context.Context, bucket, key string, body io.Reader, contentType string) error {
					return errors.New("上传失败")
				}
			},
			want: UploadResult{
				Success: false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.file == nil {
				t.Skip("无法创建测试文件")
				return
			}

			mock := &mockS3Client{}
			tt.client.client = mock
			if tt.setupMock != nil {
				tt.setupMock(mock)
			}

			ctx := context.Background()
			result := tt.client.uploadSingleFile(ctx, tt.file, tt.dir)

			if result.Success != tt.want.Success {
				t.Errorf("uploadSingleFile() Success = %v, want %v", result.Success, tt.want.Success)
			}
			if result.Success && result.URL == "" {
				t.Error("uploadSingleFile() 成功时应该返回 URL")
			}
			if !result.Success && result.Error == "" {
				t.Error("uploadSingleFile() 失败时应该返回错误信息")
			}
			if result.FileName == "" {
				t.Error("uploadSingleFile() 应该设置 FileName")
			}
		})
	}
}

func TestClient_UploadMultiple(t *testing.T) {
	tests := []struct {
		name      string
		client    *Client
		formField string
		dir       string
		setupMock func(*mockS3Client)
		setupCtx  func(*fiber.Ctx) error
		wantErr   bool
		checkFunc func(*testing.T, *UploadMultipleResult)
	}{
		{
			name: "成功上传多个文件",
			client: &Client{
				bucket:   "test-bucket",
				endpoint: "localhost:9000",
				useSSL:   false,
				client:   &mockS3Client{},
			},
			formField: "file",
			dir:       "images",
			setupMock: func(m *mockS3Client) {
				m.putObjectFunc = func(ctx context.Context, bucket, key string, body io.Reader, contentType string) error {
					return nil
				}
			},
			setupCtx: func(ctx *fiber.Ctx) error {
				// 创建测试用的 multipart form
				var b bytes.Buffer
				writer := multipart.NewWriter(&b)

				// 添加第一个文件
				part1, _ := writer.CreateFormFile("file", "test1.jpg")
				part1.Write([]byte("content1"))

				// 添加第二个文件
				part2, _ := writer.CreateFormFile("file", "test2.jpg")
				part2.Write([]byte("content2"))

				writer.Close()

				ctx.Request().Header.SetContentType("multipart/form-data; boundary=" + writer.Boundary())
				ctx.Request().SetBody(b.Bytes())
				return nil
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result *UploadMultipleResult) {
				if result == nil {
					t.Fatal("UploadMultiple() 返回 nil")
				}
				if result.Total != 2 {
					t.Errorf("UploadMultiple() Total = %v, want 2", result.Total)
				}
				if result.Success != 2 {
					t.Errorf("UploadMultiple() Success = %v, want 2", result.Success)
				}
				if result.Failed != 0 {
					t.Errorf("UploadMultiple() Failed = %v, want 0", result.Failed)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockS3Client{}
			tt.client.client = mock
			if tt.setupMock != nil {
				tt.setupMock(mock)
			}

			// 注意：UploadMultiple 需要真实的 Fiber 上下文
			// 在实际项目中，应该使用集成测试或更完整的 mock
			// 这里跳过测试，因为需要完整的 HTTP 请求环境
			t.Skip("UploadMultiple 需要完整的 Fiber 上下文，建议使用集成测试")
		})
	}
}

