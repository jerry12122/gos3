package s3client

import (
	"context"
	"errors"
	"testing"
)

func TestClient_DeleteByURL(t *testing.T) {
	tests := []struct {
		name      string
		client    *Client
		urls      []string
		setupMock func(*mockS3Client)
		wantErr   bool
		checkFunc func(*testing.T, *DeleteMultipleResult)
	}{
		{
			name: "成功删除单个文件",
			client: &Client{
				bucket:   "test-bucket",
				endpoint: "localhost:9000",
				useSSL:   false,
				client:   &mockS3Client{},
			},
			urls: []string{"http://localhost:9000/test-bucket/images/test.jpg"},
			setupMock: func(m *mockS3Client) {
				m.deleteObjectFunc = func(ctx context.Context, bucket, key string) error {
					if bucket != "test-bucket" {
						t.Errorf("bucket = %v, want test-bucket", bucket)
					}
					if key != "images/test.jpg" {
						t.Errorf("key = %v, want images/test.jpg", key)
					}
					return nil
				}
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result *DeleteMultipleResult) {
				if result == nil {
					t.Fatal("DeleteByURL() 返回 nil")
				}
				if result.Total != 1 {
					t.Errorf("DeleteByURL() Total = %v, want 1", result.Total)
				}
				if result.Success != 1 {
					t.Errorf("DeleteByURL() Success = %v, want 1", result.Success)
				}
				if result.Failed != 0 {
					t.Errorf("DeleteByURL() Failed = %v, want 0", result.Failed)
				}
				if len(result.Results) != 1 {
					t.Errorf("DeleteByURL() Results 长度 = %v, want 1", len(result.Results))
				}
				if !result.Results[0].Success {
					t.Error("DeleteByURL() 第一个结果应该成功")
				}
			},
		},
		{
			name: "成功删除多个文件",
			client: &Client{
				bucket:   "test-bucket",
				endpoint: "localhost:9000",
				useSSL:   false,
				client:   &mockS3Client{},
			},
			urls: []string{
				"http://localhost:9000/test-bucket/images/test1.jpg",
				"http://localhost:9000/test-bucket/images/test2.jpg",
			},
			setupMock: func(m *mockS3Client) {
				m.deleteObjectFunc = func(ctx context.Context, bucket, key string) error {
					return nil
				}
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result *DeleteMultipleResult) {
				if result == nil {
					t.Fatal("DeleteByURL() 返回 nil")
				}
				if result.Total != 2 {
					t.Errorf("DeleteByURL() Total = %v, want 2", result.Total)
				}
				if result.Success != 2 {
					t.Errorf("DeleteByURL() Success = %v, want 2", result.Success)
				}
				if result.Failed != 0 {
					t.Errorf("DeleteByURL() Failed = %v, want 0", result.Failed)
				}
			},
		},
		{
			name: "部分文件删除失败",
			client: &Client{
				bucket:   "test-bucket",
				endpoint: "localhost:9000",
				useSSL:   false,
				client:   &mockS3Client{},
			},
			urls: []string{
				"http://localhost:9000/test-bucket/images/test1.jpg",
				"http://localhost:9000/test-bucket/images/test2.jpg",
			},
			setupMock: func(m *mockS3Client) {
				callCount := 0
				m.deleteObjectFunc = func(ctx context.Context, bucket, key string) error {
					callCount++
					if callCount == 1 {
						return nil
					}
					return errors.New("删除失败")
				}
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result *DeleteMultipleResult) {
				if result == nil {
					t.Fatal("DeleteByURL() 返回 nil")
				}
				if result.Total != 2 {
					t.Errorf("DeleteByURL() Total = %v, want 2", result.Total)
				}
				if result.Success != 1 {
					t.Errorf("DeleteByURL() Success = %v, want 1", result.Success)
				}
				if result.Failed != 1 {
					t.Errorf("DeleteByURL() Failed = %v, want 1", result.Failed)
				}
				if result.Results[0].Success != true {
					t.Error("第一个结果应该成功")
				}
				if result.Results[1].Success != false {
					t.Error("第二个结果应该失败")
				}
			},
		},
		{
			name: "所有文件删除失败",
			client: &Client{
				bucket:   "test-bucket",
				endpoint: "localhost:9000",
				useSSL:   false,
				client:   &mockS3Client{},
			},
			urls: []string{"http://localhost:9000/test-bucket/images/test.jpg"},
			setupMock: func(m *mockS3Client) {
				m.deleteObjectFunc = func(ctx context.Context, bucket, key string) error {
					return errors.New("删除失败")
				}
			},
			wantErr: true,
			checkFunc: func(t *testing.T, result *DeleteMultipleResult) {
				if result == nil {
					t.Fatal("DeleteByURL() 返回 nil")
				}
				if result.Success != 0 {
					t.Errorf("DeleteByURL() Success = %v, want 0", result.Success)
				}
				if result.Failed != 1 {
					t.Errorf("DeleteByURL() Failed = %v, want 1", result.Failed)
				}
			},
		},
		{
			name: "空 URL 列表",
			client: &Client{
				bucket: "test-bucket",
				client: &mockS3Client{},
			},
			urls:    []string{},
			wantErr: true,
		},
		{
			name: "URL 格式错误",
			client: &Client{
				bucket:   "test-bucket",
				endpoint: "localhost:9000",
				useSSL:   false,
				client:   &mockS3Client{},
			},
			urls: []string{"invalid-url"},
			setupMock: func(m *mockS3Client) {
				// 不应该调用 deleteObjectFunc
			},
			wantErr: true, // 所有文件都失败时返回错误
			checkFunc: func(t *testing.T, result *DeleteMultipleResult) {
				if result == nil {
					t.Fatal("DeleteByURL() 返回 nil")
				}
				if result.Failed != 1 {
					t.Errorf("DeleteByURL() Failed = %v, want 1", result.Failed)
				}
				if result.Results[0].Success {
					t.Error("URL 格式错误应该失败")
				}
			},
		},
		{
			name: "使用自定义 BaseURL",
			client: &Client{
				bucket:   "test-bucket",
				endpoint: "localhost:9000",
				useSSL:   false,
				baseURL:  "https://cdn.example.com",
				client:   &mockS3Client{},
			},
			urls: []string{"https://cdn.example.com/images/test.jpg"},
			setupMock: func(m *mockS3Client) {
				m.deleteObjectFunc = func(ctx context.Context, bucket, key string) error {
					if key != "images/test.jpg" {
						t.Errorf("key = %v, want images/test.jpg", key)
					}
					return nil
				}
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result *DeleteMultipleResult) {
				if result == nil {
					t.Fatal("DeleteByURL() 返回 nil")
				}
				if result.Success != 1 {
					t.Errorf("DeleteByURL() Success = %v, want 1", result.Success)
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

			result, err := tt.client.DeleteByURL(tt.urls)
			if (err != nil) != tt.wantErr {
				t.Errorf("DeleteByURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.checkFunc != nil {
				tt.checkFunc(t, result)
			}
		})
	}
}

