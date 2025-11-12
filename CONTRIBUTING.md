# 貢獻指南

歡迎為 s3client 專案做出貢獻！我們歡迎各種類型的貢獻，包括錯誤修復、功能增強、文檔改進等。

## 開始之前

在開始貢獻之前，請：

1. 閱讀並理解 [README.md](README.md)
2. 檢查 [Issues](../../issues) 頁面，看看是否已經有人報告了類似的問題
3. 如果是新功能，請先開一個 Issue 討論需求

## 開發環境設置

### 系統需求

- Go 1.21 或更高版本
- Git

### 克隆專案

```bash
git clone https://github.com/jerry12122/gos3.git
cd gos3
```

### 安裝依賴

```bash
go mod download
```

### 運行測試

```bash
# 運行所有測試
go test -v ./...

# 運行特定測試
go test -v -run TestClient_Upload

# 查看測試覆蓋率
go test -cover
```

## 開發流程

### 1. 建立功能分支

```bash
# 從 main 分支建立新分支
git checkout -b feature/your-feature-name

# 或者修復 bug
git checkout -b fix/issue-number-description
```

### 2. 編寫程式碼

遵循以下編碼標準：

- 使用 `gofmt` 格式化程式碼
- 添加適當的註釋和文檔
- 為新功能編寫測試
- 確保所有測試通過

### 3. 程式碼風格

- 使用 `gofmt` 自動格式化
- 變數和函數使用駝峰命名法
- 中文註釋優先，重要的註釋可以使用英文
- 保持程式碼簡潔清晰

### 4. 編寫測試

- 為所有新功能編寫單元測試
- 測試覆蓋率應盡可能高
- 使用表格驅動測試處理多種情況
- mock 外部依賴（如 AWS S3）

### 5. 提交程式碼

```bash
# 檢查變更
git status
git diff

# 添加檔案
git add .

# 提交變更 (使用清晰的提交訊息)
git commit -m "feat: add new upload feature

- Add UploadMultiple method for batch uploads
- Add comprehensive tests for new functionality
- Update documentation"
```

### 6. 推送分支

```bash
git push origin feature/your-feature-name
```

### 7. 建立 Pull Request

1. 前往 GitHub 上的專案頁面
2. 點擊 "Pull Request" 按鈕
3. 選擇你的分支作為比較分支
4. 填寫 PR 描述，包括：
   - 變更的詳細說明
   - 相關的 Issue 編號
   - 測試方式
   - 任何 breaking changes

## 測試要求

### 單元測試

- 所有新程式碼必須有對應的測試
- 測試檔案命名為 `*_test.go`
- 使用 Go 標準測試框架

### 整合測試

- 對於需要外部服務的功能，提供整合測試範例
- 使用環境變數配置測試環境
- 避免在 CI 中運行需要真實 AWS 憑證的測試

### 測試覆蓋率

- 目標覆蓋率：> 60%
- 使用 `go test -cover` 檢查覆蓋率
- CI 會自動檢查覆蓋率

## 程式碼檢查

在提交 PR 之前，請確保：

```bash
# 格式檢查
gofmt -s -l .

# 模組檢查
go mod tidy

# 建置檢查
go build ./...

# 測試檢查
go test -v -race ./...

# 靜態分析 (如果安裝了 golangci-lint)
golangci-lint run
```

## 提交訊息格式

使用清晰且描述性的提交訊息：

```
type: description

[optional body]

[optional footer]
```

類型包括：
- `feat`: 新功能
- `fix`: 錯誤修復
- `docs`: 文檔更新
- `style`: 程式碼格式調整
- `refactor`: 程式碼重構
- `test`: 測試相關
- `chore`: 建置工具或輔助功能

範例：
```
feat: add UploadMultiple method

Add support for uploading multiple files in a single request.
Includes comprehensive error handling and progress tracking.

Fixes #123
```

## 行為準則

- 保持友善和尊重
- 提供建設性的回饋
- 接受維護者的決定
- 專注於技術討論

## 獲得幫助

如果您有任何問題：

1. 檢查現有的 [Issues](../../issues)
2. 查看 [文檔](README.md)
3. 在相關 Issue 下留言
4. 聯繫維護者

感謝您的貢獻！🎉
