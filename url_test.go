package s3client

import (
	"testing"
)

func TestClient_buildFileURL(t *testing.T) {
	tests := []struct {
		name      string
		client    *Client
		objectKey string
		want      string
	}{
		{
			name: "使用自定义 BaseURL",
			client: &Client{
				baseURL:  "https://cdn.example.com",
				endpoint: "localhost:9000",
				bucket:   "test-bucket",
				useSSL:   false,
			},
			objectKey: "images/test.jpg",
			want:      "https://cdn.example.com/images/test.jpg",
		},
		{
			name: "使用自定义 BaseURL（带尾随斜杠）",
			client: &Client{
				baseURL:  "https://cdn.example.com/",
				endpoint: "localhost:9000",
				bucket:   "test-bucket",
				useSSL:   false,
			},
			objectKey: "images/test.jpg",
			want:      "https://cdn.example.com/images/test.jpg",
		},
		{
			name: "使用默认格式（HTTP）",
			client: &Client{
				baseURL:  "",
				endpoint: "localhost:9000",
				bucket:   "test-bucket",
				useSSL:   false,
			},
			objectKey: "images/test.jpg",
			want:      "http://localhost:9000/test-bucket/images/test.jpg",
		},
		{
			name: "使用默认格式（HTTPS）",
			client: &Client{
				baseURL:  "",
				endpoint: "s3.amazonaws.com",
				bucket:   "test-bucket",
				useSSL:   true,
			},
			objectKey: "documents/file.pdf",
			want:      "https://s3.amazonaws.com/test-bucket/documents/file.pdf",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.client.buildFileURL(tt.objectKey)
			if got != tt.want {
				t.Errorf("buildFileURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClient_buildObjectKey(t *testing.T) {
	tests := []struct {
		name     string
		dir      string
		fileName string
		want     string
	}{
		{
			name:     "空目录",
			dir:      "",
			fileName: "test.jpg",
			want:     "test.jpg",
		},
		{
			name:     "单层目录",
			dir:      "images",
			fileName: "test.jpg",
			want:     "images/test.jpg",
		},
		{
			name:     "多层目录",
			dir:      "images/2024",
			fileName: "test.jpg",
			want:     "images/2024/test.jpg",
		},
		{
			name:     "目录带前导斜杠",
			dir:      "/images",
			fileName: "test.jpg",
			want:     "images/test.jpg",
		},
		{
			name:     "目录带尾随斜杠",
			dir:      "images/",
			fileName: "test.jpg",
			want:     "images/test.jpg",
		},
		{
			name:     "目录带前后斜杠",
			dir:      "/images/",
			fileName: "test.jpg",
			want:     "images/test.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &Client{}
			got := client.buildObjectKey(tt.dir, tt.fileName)
			if got != tt.want {
				t.Errorf("buildObjectKey() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClient_extractKeyFromURL(t *testing.T) {
	tests := []struct {
		name    string
		client  *Client
		url     string
		want    string
		wantErr bool
	}{
		{
			name: "从自定义 BaseURL 提取",
			client: &Client{
				baseURL:  "https://cdn.example.com",
				endpoint: "localhost:9000",
				bucket:   "test-bucket",
				useSSL:   false,
			},
			url:     "https://cdn.example.com/images/test.jpg",
			want:    "images/test.jpg",
			wantErr: false,
		},
		{
			name: "从默认格式提取（HTTP）",
			client: &Client{
				baseURL:  "",
				endpoint: "localhost:9000",
				bucket:   "test-bucket",
				useSSL:   false,
			},
			url:     "http://localhost:9000/test-bucket/images/test.jpg",
			want:    "images/test.jpg",
			wantErr: false,
		},
		{
			name: "从默认格式提取（HTTPS）",
			client: &Client{
				baseURL:  "",
				endpoint: "s3.amazonaws.com",
				bucket:   "test-bucket",
				useSSL:   true,
			},
			url:     "https://s3.amazonaws.com/test-bucket/documents/file.pdf",
			want:    "documents/file.pdf",
			wantErr: false,
		},
		{
			name: "URL 格式不匹配",
			client: &Client{
				baseURL:  "",
				endpoint: "localhost:9000",
				bucket:   "test-bucket",
				useSSL:   false,
			},
			url:     "https://other-domain.com/file.jpg",
			want:    "",
			wantErr: true,
		},
		{
			name: "自定义 BaseURL 不匹配",
			client: &Client{
				baseURL:  "https://cdn.example.com",
				endpoint: "localhost:9000",
				bucket:   "test-bucket",
				useSSL:   false,
			},
			url:     "https://other-cdn.com/file.jpg",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.client.extractKeyFromURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("extractKeyFromURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("extractKeyFromURL() = %v, want %v", got, tt.want)
			}
		})
	}
}
