package s3client

import (
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "有效配置",
			cfg: &Config{
				Endpoint:  "localhost:9000",
				Region:    "us-east-1",
				Bucket:    "test-bucket",
				AccessKey: "minioadmin",
				Secret:    "minioadmin",
				UseSSL:    false,
			},
			wantErr: false,
		},
		{
			name: "使用 SSL",
			cfg: &Config{
				Endpoint:  "s3.amazonaws.com",
				Region:    "us-east-1",
				Bucket:    "test-bucket",
				AccessKey: "access-key",
				Secret:    "secret-key",
				UseSSL:    true,
			},
			wantErr: false,
		},
		{
			name: "带自定义 BaseURL",
			cfg: &Config{
				Endpoint:  "localhost:9000",
				Region:    "us-east-1",
				Bucket:    "test-bucket",
				AccessKey: "minioadmin",
				Secret:    "minioadmin",
				UseSSL:    false,
				BaseURL:   "https://cdn.example.com",
			},
			wantErr: false,
		},
		{name: "nil 配置", cfg: nil, wantErr: true},
		{name: "缺少 Endpoint", cfg: &Config{Bucket: "test-bucket"}, wantErr: true},
		{name: "缺少 Bucket", cfg: &Config{Endpoint: "localhost:9000"}, wantErr: true},
		{name: "Endpoint 包含協定", cfg: &Config{Endpoint: "http://localhost:9000", Bucket: "test-bucket"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := New(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client == nil {
				t.Error("New() 返回 nil client")
			}
			if !tt.wantErr {
				if client.bucket != tt.cfg.Bucket {
					t.Errorf("client.bucket = %v, want %v", client.bucket, tt.cfg.Bucket)
				}
				if client.endpoint != tt.cfg.Endpoint {
					t.Errorf("client.endpoint = %v, want %v", client.endpoint, tt.cfg.Endpoint)
				}
				if client.useSSL != tt.cfg.UseSSL {
					t.Errorf("client.useSSL = %v, want %v", client.useSSL, tt.cfg.UseSSL)
				}
				if client.baseURL != tt.cfg.BaseURL {
					t.Errorf("client.baseURL = %v, want %v", client.baseURL, tt.cfg.BaseURL)
				}
			}
		})
	}
}
