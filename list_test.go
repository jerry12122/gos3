package s3client

import (
	"context"
	"testing"
)

func TestClient_List(t *testing.T) {
	tests := []struct {
		name      string
		client    *Client
		prefix    string
		maxKeys   int32
		setupMock func(*mockS3Client)
		wantErr   bool
		checkFunc func(*testing.T, *ListResult)
	}{
		{
			name: "成功列出文件",
			client: &Client{
				bucket: "test-bucket",
				client: &mockS3Client{},
			},
			prefix:  "images",
			maxKeys: 10,
			setupMock: func(m *mockS3Client) {
				m.listObjectsFunc = func(ctx context.Context, bucket, prefix string, maxKeys int32) ([]ObjectInfo, error) {
					return []ObjectInfo{
						{
							Key:          "images/test1.jpg",
							Size:         1024,
							LastModified: "2024-01-01 12:00:00",
							ETag:         "etag1",
						},
						{
							Key:          "images/test2.jpg",
							Size:         2048,
							LastModified: "2024-01-02 12:00:00",
							ETag:         "etag2",
						},
					}, nil
				}
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result *ListResult) {
				if result == nil {
					t.Fatal("List() 返回 nil")
				}
				if result.Total != 2 {
					t.Errorf("List() Total = %v, want 2", result.Total)
				}
				if len(result.Objects) != 2 {
					t.Errorf("List() Objects 长度 = %v, want 2", len(result.Objects))
				}
				if result.Prefix != "images" {
					t.Errorf("List() Prefix = %v, want images", result.Prefix)
				}
			},
		},
		{
			name: "空结果",
			client: &Client{
				bucket: "test-bucket",
				client: &mockS3Client{},
			},
			prefix:  "empty",
			maxKeys: 10,
			setupMock: func(m *mockS3Client) {
				m.listObjectsFunc = func(ctx context.Context, bucket, prefix string, maxKeys int32) ([]ObjectInfo, error) {
					return []ObjectInfo{}, nil
				}
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result *ListResult) {
				if result == nil {
					t.Fatal("List() 返回 nil")
				}
				if result.Total != 0 {
					t.Errorf("List() Total = %v, want 0", result.Total)
				}
			},
		},
		{
			name: "maxKeys 为 0 时使用默认值",
			client: &Client{
				bucket: "test-bucket",
				client: &mockS3Client{},
			},
			prefix:  "",
			maxKeys: 0,
			setupMock: func(m *mockS3Client) {
				m.listObjectsFunc = func(ctx context.Context, bucket, prefix string, maxKeys int32) ([]ObjectInfo, error) {
					if maxKeys != 1000 {
						t.Errorf("maxKeys = %v, want 1000", maxKeys)
					}
					return []ObjectInfo{}, nil
				}
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result *ListResult) {
				if result == nil {
					t.Fatal("List() 返回 nil")
				}
			},
		},
		{
			name: "前缀路径清理",
			client: &Client{
				bucket: "test-bucket",
				client: &mockS3Client{},
			},
			prefix:  "/images/",
			maxKeys: 10,
			setupMock: func(m *mockS3Client) {
				m.listObjectsFunc = func(ctx context.Context, bucket, prefix string, maxKeys int32) ([]ObjectInfo, error) {
					if prefix != "images/" {
						t.Errorf("prefix = %v, want images/", prefix)
					}
					return []ObjectInfo{}, nil
				}
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result *ListResult) {
				if result == nil {
					t.Fatal("List() 返回 nil")
				}
				if result.Prefix != "images" {
					t.Errorf("List() Prefix = %v, want images", result.Prefix)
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

			// 设置 endpoint 和 useSSL 以便 buildFileURL 正常工作
			if tt.client.endpoint == "" {
				tt.client.endpoint = "localhost:9000"
			}

			result, err := tt.client.List(tt.prefix, tt.maxKeys)
			if (err != nil) != tt.wantErr {
				t.Errorf("List() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.checkFunc != nil {
				tt.checkFunc(t, result)
			}
		})
	}
}

func Test_formatFileSize(t *testing.T) {
	tests := []struct {
		name string
		size int64
		want string
	}{
		{
			name: "字节",
			size: 512,
			want: "512 B",
		},
		{
			name: "KB",
			size: 1024,
			want: "1.0 KB",
		},
		{
			name: "MB",
			size: 1024 * 1024,
			want: "1.0 MB",
		},
		{
			name: "GB",
			size: 1024 * 1024 * 1024,
			want: "1.0 GB",
		},
		{
			name: "TB",
			size: 1024 * 1024 * 1024 * 1024,
			want: "1.0 TB",
		},
		{
			name: "小数",
			size: 1536,
			want: "1.5 KB",
		},
		{
			name: "大文件",
			size: 5 * 1024 * 1024 * 1024,
			want: "5.0 GB",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatFileSize(tt.size)
			if got != tt.want {
				t.Errorf("formatFileSize() = %v, want %v", got, tt.want)
			}
		})
	}
}
