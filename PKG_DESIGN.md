# S3 客戶端 Package 設計文件

## 概述

將 S3 物件儲存操作封裝成一個獨立的 package，提供簡潔的 API 介面，支援透過 Fiber 框架上傳、列出和刪除檔案到 AWS S3 物件儲存。同時相容 MinIO 等 S3 相容的物件儲存服務。

## Package 結構

```
pkg/
  └── s3client/
      ├── s3client.go      # 主要結構體、配置、類型定義和初始化
      ├── client.go        # S3 客戶端底層實現
      ├── upload.go        # 上傳功能
      ├── list.go          # 列表功能
      ├── delete.go        # 刪除功能
      ├── url.go           # URL 工具函數
      ├── s3client_test.go # 客戶端初始化測試
      ├── client_test.go   # 客戶端實現測試（包含 mock 客戶端）
      ├── upload_test.go   # 上傳功能測試
      ├── list_test.go     # 列表功能測試
      ├── delete_test.go   # 刪除功能測試
      └── url_test.go      # URL 工具函數測試
```

**文件說明：**
- `s3client.go`: 包含 `Config` 配置結構體、`Client` 主結構體、所有類型定義（`UploadResult`、`ListResult`、`DeleteResult` 等）和 `New` 初始化函數
- `client.go`: 包含 S3 客戶端的底層實現（`s3ClientInterface` 介面和 `s3ClientImpl` 實現）
- `upload.go`: 檔案上傳相關功能（單檔案和多檔案上傳）
- `list.go`: 檔案列表功能
- `delete.go`: 檔案刪除功能
- `url.go`: URL 構建和解析工具函數
- 測試文件：每個功能模組都有對應的測試文件，mock 客戶端定義在 `client_test.go` 中

## 核心介面設計

### 1. Config 配置結構體

```go
type Config struct {
    // S3 配置（相容 MinIO）
    Endpoint  string // S3 服務端點位址，例如: "s3.amazonaws.com" 或 "localhost:9000" (MinIO)
    Region    string // AWS 區域，例如: "us-east-1"
    Bucket    string // 儲存桶名稱
    AccessKey string // 存取金鑰（AWS Access Key ID 或 MinIO Access Key）
    Secret    string // 秘密金鑰（AWS Secret Access Key 或 MinIO Secret Key）
    UseSSL    bool   // 是否使用 SSL/TLS
    BaseURL   string // 自訂公開 URL 前綴（可選），用於隱藏 bucket 或使用 CDN
}
```

### 2. Client 結構體

```go
type Client struct {
    client   s3ClientInterface  // S3 客戶端介面
    bucket   string             // 儲存桶名稱
    endpoint string             // S3 服務端點位址
    useSSL   bool               // 是否使用 SSL/TLS
    baseURL  string             // 自訂公開 URL 前綴
}
```

### 3. New 初始化函數

```go
// New 建立並初始化 Client 實例
// 參數:
//   - cfg: S3 配置資訊（相容 MinIO）
// 返回:
//   - *Client: Client 實例
//   - error: 初始化錯誤
func New(cfg *Config) (*Client, error)
```

**功能：**
- 根據配置建立 S3 客戶端
- 設定自訂端點解析器（適配 MinIO 等 S3 相容服務）
- 配置存取憑證和區域
- 初始化 AWS S3 客戶端
- 儲存配置資訊（bucket、endpoint、baseURL 等）

### 4. Upload 上傳方法

```go
// Upload 上傳檔案到 S3（相容 MinIO）
// 參數:
//   - ctx: Fiber 上下文
//   - formFieldName: 表單欄位名稱，預設為 "file"
//   - dir: 可選的目錄路徑，例如: "images/2024" 或 "documents"，空字串表示根目錄
// 返回:
//   - string: 檔案存取 URL
//   - error: 上傳錯誤
func (c *Client) Upload(ctx *fiber.Ctx, formFieldName string, dir string) (string, error)
```

**功能：**
- 從 Fiber 上下文接收檔案（multipart form data）
- 產生唯一檔案名稱（UUID + 副檔名）
- 組合目錄路徑和檔案名稱（如果指定了目錄）
- 開啟檔案串流
- 建構 S3 PutObject 請求
- 執行上傳到 S3 或 MinIO 的指定目錄
- 產生並返回檔案存取 URL

### 5. UploadMultiple 多檔案上傳方法

```go
// UploadMultiple 上傳多個檔案到 S3（相容 MinIO）
// 參數:
//   - ctx: Fiber 上下文
//   - formFieldName: 表單欄位名稱，預設為 "file"
//   - dir: 可選的目錄路徑，例如: "images/2024" 或 "documents"，空字串表示根目錄
// 返回:
//   - *UploadMultipleResult: 多檔案上傳結果
//   - error: 整體錯誤（僅在所有檔案都失敗時返回）
func (c *Client) UploadMultiple(ctx *fiber.Ctx, formFieldName string, dir string) (*UploadMultipleResult, error)
```

**功能：**
- 從 Fiber 上下文接收多個檔案（multipart form data）
- 逐一上傳每個檔案
- 為每個檔案產生唯一檔案名稱（UUID + 副檔名）
- 組合目錄路徑和檔案名稱（如果指定了目錄）
- 返回每個檔案的上傳結果（成功或失敗）
- 統計總數、成功數和失敗數

**結果結構：**
```go
// UploadResult 單個檔案上傳結果
type UploadResult struct {
    URL          string // 檔案存取 URL
    OriginalName string // 原始檔案名稱
    FileName     string // 上傳後的檔案名稱（UUID）
    Success      bool   // 是否上傳成功
    Error        string // 錯誤訊息（如果失敗）
}

// UploadMultipleResult 多檔案上傳結果
type UploadMultipleResult struct {
    Results []UploadResult // 每個檔案的上傳結果
    Total   int            // 總檔案數
    Success int            // 成功上傳的檔案數
    Failed  int            // 失敗的檔案數
}
```

### 6. List 列出檔案方法

```go
// List 列出儲存桶中的檔案
// 參數:
//   - prefix: 可選的前綴（目錄路徑），例如: "images/2024" 或 "documents"，空字串表示列出所有
//   - maxKeys: 最大返回數量，預設為 1000
//
// 返回:
//   - *ListResult: 列表結果
//   - error: 錯誤
func (c *Client) List(prefix string, maxKeys int32) (*ListResult, error)
```

**功能：**
- 列出 S3 儲存桶中的檔案
- 支援按前綴（目錄路徑）過濾
- 限制返回數量（分頁支援）
- 返回每個檔案的詳細資訊（URL、大小、修改時間等）
- 自動格式化檔案大小

**結果結構：**
```go
// ListResult 列表結果
type ListResult struct {
    Objects []FileInfo // 檔案列表
    Total   int        // 總檔案數
    Prefix  string     // 查詢前綴（目錄路徑）
}

// FileInfo 檔案資訊
type FileInfo struct {
    Key           string // 物件鍵（路徑）
    URL           string // 檔案存取 URL
    Size          int64  // 檔案大小（位元組）
    SizeFormatted string // 格式化後的檔案大小（如 "1.5 MB"）
    LastModified  string // 最後修改時間
    ETag          string // ETag
}
```

### 7. DeleteByURL 刪除檔案方法

```go
// DeleteByURL 根據 URL 刪除檔案（支援多個 URL）
// 參數:
//   - urls: 檔案 URL 列表
//
// 返回:
//   - *DeleteMultipleResult: 刪除結果
//   - error: 整體錯誤（僅在所有檔案都失敗時返回）
func (c *Client) DeleteByURL(urls []string) (*DeleteMultipleResult, error)
```

**功能：**
- 根據 URL 刪除檔案
- 支援一次刪除多個檔案
- 自動從 URL 中提取 object key（支援 BaseURL 和預設格式）
- 返回每個檔案的刪除結果（成功或失敗）
- 統計總數、成功數和失敗數

**結果結構：**
```go
// DeleteResult 單個檔案刪除結果
type DeleteResult struct {
    URL     string // 檔案 URL
    Key     string // 物件鍵（路徑）
    Success bool   // 是否刪除成功
    Error   string // 錯誤訊息（如果失敗）
}

// DeleteMultipleResult 多檔案刪除結果
type DeleteMultipleResult struct {
    Results []DeleteResult // 每個檔案的刪除結果
    Total   int           // 總檔案數
    Success int           // 成功刪除的檔案數
    Failed  int           // 失敗的檔案數
}
```

## 工作流程

### 1. 初始化階段

```
使用者呼叫 New(cfg) 
  → 建立 S3 客戶端
  → 配置端點解析器（適配 MinIO）
  → 設定存取憑證
  → 返回 Client 實例
```

### 2. 上傳階段

```
使用者呼叫 Upload(ctx, "file", "images/2024")
  → 從 ctx.FormFile("file") 取得檔案
  → 產生 UUID 檔案名稱
  → 組合目錄路徑和檔案名稱（處理路徑格式）
  → 開啟檔案串流
  → 建構 S3 PutObject 請求（包含完整路徑）
  → 執行上傳到指定目錄
  → 產生檔案 URL（包含目錄路徑）
  → 返回 URL
```

## 使用範例

### AWS S3 基本用法

```go
package main

import (
    "log"
    "github.com/gofiber/fiber/v2"
    "your-module/pkg/s3client"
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
        url, err := clientInstance.Upload(c, "file")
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

### 使用自訂 BaseURL（隱藏 Bucket 或使用 CDN）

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

clientInstance, err := s3client.New(cfg)
// 上傳後的 URL 將是: https://cdn.example.com/images/2024/uuid.jpg
// 而不是: https://s3.amazonaws.com/my-private-bucket/images/2024/uuid.jpg
```

**使用場景：**
- 隱藏 bucket 名稱，保護內部結構
- 使用 CDN 加速檔案存取
- 使用自訂域名，提升品牌形象
- 透過反向代理提供檔案服務

### 自訂表單欄位名稱

```go
// 使用自訂表單欄位名稱
url, err := clientInstance.Upload(c, "myfile", "")
```

### 多檔案上傳

```go
// 上傳多個檔案
result, err := clientInstance.UploadMultiple(c, "file", "images/2024")
if err != nil {
    // 處理錯誤（即使部分成功，也可能返回錯誤）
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

**回應範例：**
```json
{
  "success": true,
  "total": 3,
  "success": 2,
  "failed": 1,
  "results": [
    {
      "url": "https://cdn.example.com/images/2024/uuid1.jpg",
      "originalName": "photo1.jpg",
      "fileName": "uuid1.jpg",
      "success": true,
      "error": ""
    },
    {
      "url": "https://cdn.example.com/images/2024/uuid2.jpg",
      "originalName": "photo2.jpg",
      "fileName": "uuid2.jpg",
      "success": true,
      "error": ""
    },
    {
      "url": "",
      "originalName": "photo3.jpg",
      "fileName": "uuid3.jpg",
      "success": false,
      "error": "上傳到 S3 失敗: 檔案大小超過限制"
    }
  ],
  "dir": "images/2024"
}
```

### 列出檔案

```go
// 列出所有檔案
result, err := clientInstance.List("", 1000)
if err != nil {
    log.Fatal("列出檔案失敗:", err)
}

// 列出指定目錄的檔案
result, err := clientInstance.List("images/2024", 100)

// 處理結果
for _, file := range result.Objects {
    log.Printf("檔案: %s, 大小: %s, URL: %s", 
        file.Key, file.SizeFormatted, file.URL)
}
```

**API 使用範例：**
```
GET /list                    # 列出所有檔案
GET /list?prefix=images/2024 # 列出指定目錄的檔案
GET /list?prefix=images/2024&maxKeys=50 # 限制返回數量
```

**回應範例：**
```json
{
  "success": true,
  "total": 3,
  "prefix": "images/2024",
  "objects": [
    {
      "key": "images/2024/uuid1.jpg",
      "url": "https://cdn.example.com/images/2024/uuid1.jpg",
      "size": 1048576,
      "sizeFormatted": "1.0 MB",
      "lastModified": "2024-01-15 10:30:45",
      "etag": "\"abc123def456\""
    },
    {
      "key": "images/2024/uuid2.jpg",
      "url": "https://cdn.example.com/images/2024/uuid2.jpg",
      "size": 2048576,
      "sizeFormatted": "2.0 MB",
      "lastModified": "2024-01-15 11:20:30",
      "etag": "\"def456ghi789\""
    }
  ]
}
```

### 刪除檔案

```go
// 刪除單個檔案
result, err := clientInstance.DeleteByURL([]string{
    "https://cdn.example.com/images/2024/uuid1.jpg",
})
if err != nil {
    log.Fatal("刪除檔案失敗:", err)
}

// 刪除多個檔案
result, err := clientInstance.DeleteByURL([]string{
    "https://cdn.example.com/images/2024/uuid1.jpg",
    "https://cdn.example.com/images/2024/uuid2.jpg",
    "https://cdn.example.com/images/2024/uuid3.jpg",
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

**API 使用範例：**
```
DELETE /delete
Content-Type: application/json
{
  "urls": [
    "https://cdn.example.com/images/2024/uuid1.jpg",
    "https://cdn.example.com/images/2024/uuid2.jpg"
  ]
}

# 或使用查詢參數刪除單個檔案
DELETE /delete?url=https://cdn.example.com/images/2024/uuid1.jpg
```

**回應範例：**
```json
{
  "success": true,
  "total": 3,
  "success": 2,
  "failed": 1,
  "results": [
    {
      "url": "https://cdn.example.com/images/2024/uuid1.jpg",
      "key": "images/2024/uuid1.jpg",
      "success": true,
      "error": ""
    },
    {
      "url": "https://cdn.example.com/images/2024/uuid2.jpg",
      "key": "images/2024/uuid2.jpg",
      "success": true,
      "error": ""
    },
    {
      "url": "https://cdn.example.com/images/2024/uuid3.jpg",
      "key": "images/2024/uuid3.jpg",
      "success": false,
      "error": "刪除物件失敗: 物件不存在"
    }
  ]
}
```

### 上傳到指定目錄

```go
// 上傳到根目錄（不指定目錄）
url, err := clientInstance.Upload(c, "file", "")

// 上傳到指定目錄
url, err := clientInstance.Upload(c, "file", "images/2024")
url, err := clientInstance.Upload(c, "file", "documents/pdfs")
url, err := clientInstance.Upload(c, "file", "users/123/avatars")

// 目錄路徑會自動處理前導和尾隨斜杠
// "images/2024" 和 "/images/2024/" 都會被正確處理
```

## 錯誤處理

### 初始化錯誤
- 配置檔案無效
- S3/MinIO 連線失敗
- 憑證錯誤
- 端點配置錯誤

### 上傳錯誤
- 檔案取得失敗（400 錯誤）
- 檔案串流開啟失敗
- S3/MinIO 上傳失敗（500 錯誤）
- 儲存桶不存在或無權存取

## 返回值

### 成功返回
```go
string // 檔案存取 URL，格式: "http://host/bucket/filename" 或 "https://host/bucket/filename"
```

### 錯誤返回
```go
error // 錯誤資訊，包含詳細的錯誤描述
```

## 檔案命名規則

- 使用 UUID v4 產生唯一檔案名稱
- 保留原始檔案副檔名
- 格式：`{uuid}.{ext}`
- 範例：`550e8400-e29b-41d4-a716-446655440000.jpg`

## URL 產生規則

### 預設格式（未設定 BaseURL）

- 根據 `UseSSL` 配置選擇協定（http 或 https）
- 格式：`{protocol}://{endpoint}/{bucket}/{path}/{filename}`
- 根目錄範例：`https://s3.amazonaws.com/my-bucket/550e8400-e29b-41d4-a716-446655440000.jpg`
- 指定目錄範例：`https://s3.amazonaws.com/my-bucket/images/2024/550e8400-e29b-41d4-a716-446655440000.jpg`
- MinIO 根目錄範例：`http://localhost:9000/test-bucket/550e8400-e29b-41d4-a716-446655440000.jpg`
- MinIO 指定目錄範例：`http://localhost:9000/test-bucket/documents/550e8400-e29b-41d4-a716-446655440000.jpg`

### 自訂格式（設定 BaseURL）

- 如果配置了 `BaseURL`，則使用自訂格式
- 格式：`{baseURL}/{path}/{filename}`
- CDN 範例：`https://cdn.example.com/images/2024/550e8400-e29b-41d4-a716-446655440000.jpg`
- 自訂域名範例：`https://files.example.com/documents/550e8400-e29b-41d4-a716-446655440000.pdf`
- 隱藏 bucket 範例：`https://static.myapp.com/uploads/550e8400-e29b-41d4-a716-446655440000.jpg`

**注意：**
- `BaseURL` 應該包含完整的協議和域名（例如：`https://cdn.example.com`）
- 尾隨斜杠會自動處理，無需手動添加
- 如果 `BaseURL` 為空，則使用預設格式

## 依賴項

- `github.com/gofiber/fiber/v2` - Fiber Web 框架
- `github.com/aws/aws-sdk-go-v2/service/s3` - AWS S3 客戶端
- `github.com/aws/aws-sdk-go-v2/config` - AWS 配置
- `github.com/aws/aws-sdk-go-v2/credentials` - AWS 憑證
- `github.com/google/uuid` - UUID 產生

## 特性

1. **簡潔的 API**：提供統一的方法介面，支援上傳、列表和刪除功能
2. **自動檔案名稱產生**：使用 UUID 確保檔案名稱唯一
3. **串流式上傳**：直接串流式上傳，不經過暫存檔案
4. **S3 原生支援**：基於 AWS S3 SDK，完整支援 S3 功能
5. **MinIO 相容**：透過自訂端點解析器完美適配 MinIO 等 S3 相容服務
6. **錯誤處理**：完善的錯誤處理機制
7. **靈活配置**：支援 HTTP 和 HTTPS 協定
8. **統一介面**：同一套 API 同時支援 AWS S3 和 MinIO
9. **並發安全**：支援多人同時上傳，線程安全設計
10. **請求控制**：支援請求級別的取消和超時控制
11. **自訂 URL**：支援配置 BaseURL，可隱藏 bucket 或使用 CDN
12. **多檔案上傳**：支援一次上傳多個檔案，提供詳細的上傳結果
13. **檔案列表**：支援列出儲存桶中的檔案，可按目錄過濾和分頁
14. **檔案刪除**：支援根據 URL 刪除檔案，可一次刪除多個檔案

## 並發安全性

### 設計說明

目前的設計**完全支援多人同時上傳**，具有以下特點：

1. **線程安全的 S3 客戶端**
   - AWS SDK v2 的 `s3.Client` 是線程安全的
   - 可以在多個 goroutine 中並發使用
   - 每個請求都是獨立的，不會相互干擾

2. **唯一檔案名稱**
   - 使用 UUID v4 生成檔案名稱
   - UUID 碰撞機率極低（約 5.3×10⁻³⁷）
   - 即使在高並發情況下，檔案名稱衝突的可能性幾乎為零

3. **無共享狀態**
   - `Client` 結構體的欄位都是只讀的（初始化後不再修改）
   - `Upload` 方法內部沒有共享的可變狀態
   - 每個上傳請求都使用獨立的檔案串流

4. **請求級別的 Context**
   - 使用 Fiber 的 `UserContext()` 傳遞請求 context
   - 支援請求取消和超時控制
   - 當客戶端斷開連接時，可以自動取消上傳操作

### 使用建議

- ✅ **可以安全地**：在多個 goroutine 中並發調用 `Upload` 方法
- ✅ **可以安全地**：在多個 HTTP 請求中同時使用同一個 `Client` 實例
- ✅ **可以安全地**：在高並發環境下使用（如多個用戶同時上傳）

### 效能考量

- S3/MinIO 服務本身支援並發上傳
- 每個上傳操作都是獨立的網路請求
- 沒有鎖定或阻塞機制，不會影響並發效能

## 測試

Package 包含完整的單元測試，測試覆蓋率達到 61.1%。

### 測試文件結構

- `s3client_test.go`: 測試 `New` 函數和配置初始化
- `client_test.go`: 測試 S3 客戶端底層實現，包含 mock 客戶端定義
- `upload_test.go`: 測試檔案上傳功能
- `list_test.go`: 測試檔案列表功能
- `delete_test.go`: 測試檔案刪除功能
- `url_test.go`: 測試 URL 構建和解析功能

### 執行測試

```bash
# 執行所有測試
go test ./pkg/s3client -v

# 查看測試覆蓋率
go test ./pkg/s3client -cover

# 執行特定測試
go test ./pkg/s3client -v -run TestClient_List
```

### Mock 客戶端

測試使用 `mockS3Client` 來模擬 S3 客戶端行為，定義在 `client_test.go` 中，用於：
- 模擬上傳、列表、刪除操作
- 測試錯誤處理
- 驗證參數傳遞

## 擴充性

未來可以擴充的功能：
- 支援自訂檔案命名策略
- 支援檔案大小限制
- 支援檔案類型驗證
- 支援上傳進度回呼
- 支援批次上傳
- 支援檔案複製和移動
- 支援檔案元數據管理
- 支援預簽名 URL 生成

