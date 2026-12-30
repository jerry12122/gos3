package s3client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http/httptest"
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

// 透過 Fiber 送出真實的 multipart 請求，測試 Upload 和 UploadMultiple
func TestClient_Upload_HTTP(t *testing.T) {
	tests := []struct {
		name      string
		multiple  bool
		formField string
		files     []string
		putErr    error
		want      string
		wantErr   bool
	}{
		{name: "單檔", formField: "file", files: []string{"a.jpg"}, want: "http://localhost:9000/test-bucket/images/"},
		{name: "單檔使用預設欄位", formField: "", files: []string{"a.jpg"}, want: "http://localhost:9000/test-bucket/images/"},
		{name: "單檔欄位不存在", formField: "other", files: []string{"a.jpg"}, wantErr: true},
		{name: "單檔上傳失敗", formField: "file", files: []string{"a.jpg"}, putErr: errors.New("上傳失敗"), wantErr: true},
		{name: "多檔", multiple: true, formField: "file", files: []string{"a.jpg", "b.jpg"}, want: "2/2"},
		{name: "多檔使用預設欄位", multiple: true, formField: "", files: []string{"a.jpg", "b.jpg"}, want: "2/2"},
		{name: "多檔沒有檔案", multiple: true, formField: "file", wantErr: true},
		{name: "多檔全部失敗", multiple: true, formField: "file", files: []string{"a.jpg"}, putErr: errors.New("上傳失敗"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &Client{bucket: "test-bucket", endpoint: "localhost:9000", client: &mockS3Client{
				putObjectFunc: func(ctx context.Context, bucket, key string, body io.Reader, contentType string) error {
					return tt.putErr
				},
			}}

			app := fiber.New()
			app.Post("/", func(ctx *fiber.Ctx) error {
				if tt.multiple {
					res, err := client.UploadMultiple(ctx, tt.formField, "images")
					if err != nil {
						return err
					}
					return ctx.SendString(fmt.Sprintf("%d/%d", res.Success, res.Total))
				}
				fileURL, err := client.Upload(ctx, tt.formField, "images")
				if err != nil {
					return err
				}
				return ctx.SendString(fileURL)
			})

			var b bytes.Buffer
			writer := multipart.NewWriter(&b)
			if err := writer.WriteField("note", "x"); err != nil {
				t.Fatal(err)
			}
			for _, name := range tt.files {
				part, err := writer.CreateFormFile("file", name)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := part.Write([]byte("content")); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequest("POST", "/", &b)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			if (resp.StatusCode != 200) != tt.wantErr {
				t.Fatalf("status = %d, body = %s, wantErr %v", resp.StatusCode, body, tt.wantErr)
			}
			if !tt.wantErr && !strings.HasPrefix(string(body), tt.want) {
				t.Errorf("body = %s, want 開頭為 %s", body, tt.want)
			}
		})
	}
}
