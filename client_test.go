package s3client

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

// mockS3Client mock S3 客户端实现，用于测试
type mockS3Client struct {
	putObjectFunc    func(ctx context.Context, bucket, key string, body io.Reader, contentType string) error
	listObjectsFunc  func(ctx context.Context, bucket, prefix string, maxKeys int32) ([]ObjectInfo, error)
	deleteObjectFunc func(ctx context.Context, bucket, key string) error
}

// PutObject 实现 PutObject 方法
func (m *mockS3Client) PutObject(ctx context.Context, bucket, key string, body io.Reader, contentType string) error {
	if m.putObjectFunc != nil {
		return m.putObjectFunc(ctx, bucket, key, body, contentType)
	}
	return nil
}

// ListObjects 实现 ListObjects 方法
func (m *mockS3Client) ListObjects(ctx context.Context, bucket, prefix string, maxKeys int32) ([]ObjectInfo, error) {
	if m.listObjectsFunc != nil {
		return m.listObjectsFunc(ctx, bucket, prefix, maxKeys)
	}
	return []ObjectInfo{}, nil
}

// DeleteObject 实现 DeleteObject 方法
func (m *mockS3Client) DeleteObject(ctx context.Context, bucket, key string) error {
	if m.deleteObjectFunc != nil {
		return m.deleteObjectFunc(ctx, bucket, key)
	}
	return nil
}

// 注意：s3ClientImpl 的测试已移至 internal 包
// 这些测试需要真实的 S3 客户端或 AWS SDK mock，在实际项目中应使用集成测试

// 测试 mockS3Client 的功能
func Test_mockS3Client(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mockS3Client)
		testFunc  func(*testing.T, *mockS3Client)
	}{
		{
			name: "PutObject 成功",
			setupMock: func(m *mockS3Client) {
				m.putObjectFunc = func(ctx context.Context, bucket, key string, body io.Reader, contentType string) error {
					return nil
				}
			},
			testFunc: func(t *testing.T, m *mockS3Client) {
				err := m.PutObject(context.Background(), "bucket", "key", strings.NewReader("content"), "text/plain")
				if err != nil {
					t.Errorf("PutObject() error = %v, want nil", err)
				}
			},
		},
		{
			name: "PutObject 失败",
			setupMock: func(m *mockS3Client) {
				m.putObjectFunc = func(ctx context.Context, bucket, key string, body io.Reader, contentType string) error {
					return errors.New("上传失败")
				}
			},
			testFunc: func(t *testing.T, m *mockS3Client) {
				err := m.PutObject(context.Background(), "bucket", "key", strings.NewReader("content"), "text/plain")
				if err == nil {
					t.Error("PutObject() 应该返回错误")
				}
			},
		},
		{
			name: "ListObjects 成功",
			setupMock: func(m *mockS3Client) {
				m.listObjectsFunc = func(ctx context.Context, bucket, prefix string, maxKeys int32) ([]ObjectInfo, error) {
					return []ObjectInfo{
						{Key: "test.jpg", Size: 1024},
					}, nil
				}
			},
			testFunc: func(t *testing.T, m *mockS3Client) {
				objects, err := m.ListObjects(context.Background(), "bucket", "prefix", 10)
				if err != nil {
					t.Errorf("ListObjects() error = %v, want nil", err)
				}
				if len(objects) != 1 {
					t.Errorf("ListObjects() 返回 %d 个对象, want 1", len(objects))
				}
			},
		},
		{
			name: "DeleteObject 成功",
			setupMock: func(m *mockS3Client) {
				m.deleteObjectFunc = func(ctx context.Context, bucket, key string) error {
					return nil
				}
			},
			testFunc: func(t *testing.T, m *mockS3Client) {
				err := m.DeleteObject(context.Background(), "bucket", "key")
				if err != nil {
					t.Errorf("DeleteObject() error = %v, want nil", err)
				}
			},
		},
		{
			name: "DeleteObject 失败",
			setupMock: func(m *mockS3Client) {
				m.deleteObjectFunc = func(ctx context.Context, bucket, key string) error {
					return errors.New("删除失败")
				}
			},
			testFunc: func(t *testing.T, m *mockS3Client) {
				err := m.DeleteObject(context.Background(), "bucket", "key")
				if err == nil {
					t.Error("DeleteObject() 应该返回错误")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockS3Client{}
			if tt.setupMock != nil {
				tt.setupMock(mock)
			}
			if tt.testFunc != nil {
				tt.testFunc(t, mock)
			}
		})
	}
}
