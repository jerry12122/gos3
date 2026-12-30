package s3client

import (
	"strings"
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

// List/Upload 產生的 URL 必須可以存取，並能還原為相同的物件鍵
func TestClient_URL往返(t *testing.T) {
	for _, base := range []string{"", "https://cdn.example.com/files/"} {
		c := &Client{endpoint: "localhost:9000", bucket: "test-bucket", baseURL: base}
		for key, escaped := range map[string]string{
			"images/test.jpg": "images/test.jpg",
			"a b/c d.jpg":     "a%20b/c%20d.jpg",
			"a#b?c.jpg":       "a%23b%3Fc.jpg",
			"a+b.jpg":         "a%2Bb.jpg",
			"100%.jpg":        "100%25.jpg",
			"a%20b.jpg":       "a%2520b.jpg",
			"中文.jpg":          "%E4%B8%AD%E6%96%87.jpg",
		} {
			u := c.buildFileURL(key)
			if !strings.HasSuffix(u, "/"+escaped) {
				t.Errorf("buildFileURL(%q) = %v, want 結尾為 %v", key, u, escaped)
			}
			if got, err := c.extractKeyFromURL(u); err != nil || got != key {
				t.Errorf("extractKeyFromURL(%q) = %q, %v, want %q", u, got, err, key)
			}
		}
	}
}

func TestClient_extractKeyFromURL_特殊字元(t *testing.T) {
	c := &Client{endpoint: "localhost:9000", bucket: "test-bucket"}
	prefix := "http://localhost:9000/test-bucket/"

	// v1.0.0 產生的未編碼 URL 仍可使用
	for _, key := range []string{"a b.jpg", "中文.jpg", "a+b.jpg", "100%.jpg"} {
		if got, err := c.extractKeyFromURL(prefix + key); err != nil || got != key {
			t.Errorf("extractKeyFromURL(%q) = %q, %v", key, got, err)
		}
	}
	// 無法確定是哪個物件時必須報錯，不可刪除
	for _, key := range []string{"a.jpg?v=1", "a.jpg#top"} {
		if got, err := c.extractKeyFromURL(prefix + key); err == nil {
			t.Errorf("extractKeyFromURL(%q) = %q，應該返回錯誤", key, got)
		}
	}
}
