# S3 Client

[![Go Reference](https://pkg.go.dev/badge/github.com/jerry12122/gos3.svg)](https://pkg.go.dev/github.com/jerry12122/gos3)
[![Go Report Card](https://goreportcard.com/badge/github.com/jerry12122/gos3)](https://goreportcard.com/report/github.com/jerry12122/gos3)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

一個簡潔的 Go package，用於處理 AWS S3 和 MinIO 的檔案上傳、列表和刪除操作。支援透過 Fiber 框架進行檔案操作，並完全相容 MinIO 等 S3 相容的物件儲存服務。

## 特性

- 🚀 **簡潔的 API**：提供統一的方法介面，支援上傳、列表和刪除功能
- 🔄 **S3 & MinIO 相容**：同時支援 AWS S3 和 MinIO 等 S3 相容服務
- 📁 **目錄支援**：支援上傳到指定目錄，自動處理路徑格式
- 🔒 **並發安全**：支援多人同時上傳，線程安全設計
- 🌐 **自訂 URL**：支援配置 BaseURL，可隱藏 bucket 或使用 CDN
- 📦 **多檔案上傳**：支援一次上傳多個檔案，提供詳細的上傳結果
- 📋 **檔案列表**：支援列出儲存桶中的檔案，可按目錄過濾，超過 1000 筆會自動分頁查詢
- 🗑️ **檔案刪除**：支援根據 URL 刪除檔案，可一次刪除多個檔案

## 安裝

需要 Go 1.25 或更高版本。

```bash
go get github.com/jerry12122/gos3
```

## 快速開始

### AWS S3 基本用法

```go
package main

import (
    "log"
    "github.com/gofiber/fiber/v2"
    "github.com/jerry12122/gos3"
)

func main() {
    app := fiber.New()

    // 初始化 S3 Client (AWS S3)
    cfg := &s3client.Config{
        Endpoint:  "s3.amazonaws.com",
        Region:    "us-east-1",
        Bucket:    "my-bucket",
        AccessKey: "YOUR_AWS_ACCESS_KEY",
        Secret:    "YOUR_AWS_SECRET_KEY",
        UseSSL:    true,
        // BaseURL: "https://cdn.example.com", // 可選：自訂公開 URL
    }

    clientInstance, err := s3client.New(cfg)
    if err != nil {
        log.Fatal("初始化 S3 Client 失敗:", err)
    }

    // 上傳介面
    app.Post("/upload", func(c *fiber.Ctx) error {
        url, err := clientInstance.Upload(c, "file", "")
        if err != nil {
            return c.Status(500).JSON(fiber.Map{
                "error": err.Error(),
            })
        }

        return c.JSON(fiber.Map{
            "success": true,
            "url": url,
        })
    })

    app.Listen(":8080")
}
```

### MinIO 相容用法

```go
// 初始化 S3 Client (MinIO)
cfg := &s3client.Config{
    Endpoint:  "localhost:9000",
    Region:    "us-east-1",
    Bucket:    "test-bucket",
    AccessKey: "minioadmin",
    Secret:    "minioadmin",
    UseSSL:    false,
    // BaseURL: "https://files.example.com", // 可選：自訂公開 URL
}

clientInstance, err := s3client.New(cfg)
if err != nil {
    log.Fatal("初始化 S3 Client 失敗:", err)
}
```

## API 說明

### 配置結構

```go
type Config struct {
    Endpoint  string // S3 服務端點位址，例如: "s3.amazonaws.com" 或 "localhost:9000" (MinIO)
    Region    string // AWS 區域，例如: "us-east-1"
    Bucket    string // 儲存桶名稱
    AccessKey string // 存取金鑰
    Secret    string // 秘密金鑰
    UseSSL    bool   // 是否使用 SSL/TLS
    BaseURL   string // 自訂公開 URL 前綴（可選）
}
```

### 主要方法

#### `New(cfg *Config) (*Client, error)`

建立並初始化 S3 客戶端實例。

#### `Upload(ctx *fiber.Ctx, formFieldName string, dir string) (string, error)`

上傳單個檔案到 S3。

- `ctx`: Fiber 上下文
- `formFieldName`: 表單欄位名稱，空字串表示使用預設值 "file"
- `dir`: 可選的目錄路徑，空字串表示根目錄

#### `UploadMultiple(ctx *fiber.Ctx, formFieldName string, dir string) (*UploadMultipleResult, error)`

上傳多個檔案到 S3。

#### `List(prefix string, maxKeys int32) (*ListResult, error)`

列出儲存桶中的檔案。

- `prefix`: 可選的前綴。S3 以字首比對，`users/1` 也會包含 `users/10/...`；只要列出該目錄時請以 `/` 結尾，例如 `users/1/`
- `maxKeys`: 最大返回數量，預設為 1000，超過 1000 時會自動分頁查詢

#### `DeleteByURL(urls []string) (*DeleteMultipleResult, error)`

根據 URL 刪除檔案。

- URL 不可包含查詢參數或片段（例如 `?v=1`），否則該筆會回報失敗
- S3 刪除不存在的物件時也會回傳成功，因此 `Success` 不代表檔案原本存在

## 安全性注意事項

- 本套件**不會**檢查檔案大小與類型，`Content-Type` 和副檔名都來自使用者端。接受外部上傳時請先自行驗證，否則使用者可以上傳 HTML 並在你的網域上執行
- `dir` 不可直接使用未驗證的使用者輸入，`..` 會跳到其他目錄
- `DeleteByURL` 不會檢查權限，請先確認使用者有權刪除該檔案

## 使用範例

### 上傳到指定目錄

```go
// 上傳到根目錄
url, err := clientInstance.Upload(c, "file", "")

// 上傳到指定目錄
url, err := clientInstance.Upload(c, "file", "images/2024")
url, err := clientInstance.Upload(c, "file", "documents/pdfs")
```

### 多檔案上傳

```go
result, err := clientInstance.UploadMultiple(c, "file", "images/2024")
if err != nil {
    log.Printf("上傳完成: 成功 %d/%d", result.Success, result.Total)
}

// 處理每個檔案的結果
for _, res := range result.Results {
    if res.Success {
        log.Printf("上傳成功: %s -> %s", res.OriginalName, res.URL)
    } else {
        log.Printf("上傳失敗: %s - %s", res.OriginalName, res.Error)
    }
}
```

### 列出檔案

```go
// 列出所有檔案
result, err := clientInstance.List("", 1000)

// 列出指定目錄的檔案
result, err := clientInstance.List("images/2024/", 100)

// 處理結果
for _, file := range result.Objects {
    log.Printf("檔案: %s, 大小: %s, URL: %s",
        file.Key, file.SizeFormatted, file.URL)
}
```

### 刪除檔案

```go
// 刪除多個檔案
result, err := clientInstance.DeleteByURL([]string{
    "https://cdn.example.com/images/2024/uuid1.jpg",
    "https://cdn.example.com/images/2024/uuid2.jpg",
})

// 處理結果
for _, res := range result.Results {
    if res.Success {
        log.Printf("刪除成功: %s", res.URL)
    } else {
        log.Printf("刪除失敗: %s - %s", res.URL, res.Error)
    }
}
```

## 使用自訂 BaseURL

```go
// 使用 CDN 或自訂域名，隱藏 bucket 名稱
cfg := &s3client.Config{
    Endpoint:  "s3.amazonaws.com",
    Region:    "us-east-1",
    Bucket:    "my-private-bucket",
    AccessKey: "YOUR_AWS_ACCESS_KEY",
    Secret:    "YOUR_AWS_SECRET_KEY",
    UseSSL:    true,
    BaseURL:   "https://cdn.example.com", // 自訂公開 URL 前綴
}
```

## 測試

```bash
# 執行所有測試
go test -v

# 查看測試覆蓋率
go test -cover

# 執行特定測試
go test -v -run TestClient_Upload
```

## 依賴項

- `github.com/gofiber/fiber/v2` - Fiber Web 框架
- `github.com/aws/aws-sdk-go-v2/service/s3` - AWS S3 客戶端
- `github.com/google/uuid` - UUID 產生

## 授權

本專案採用 [MIT License](LICENSE) 授權。

## 貢獻

歡迎提交 Issue 和 Pull Request！請參閱 [CONTRIBUTING.md](CONTRIBUTING.md) 了解詳細貢獻指南。
