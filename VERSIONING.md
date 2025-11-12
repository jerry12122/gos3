# 版本管理

本專案遵循 [語意化版本控制](https://semver.org/lang/zh-TW/) (Semantic Versioning)。

## 版本格式

版本號碼格式為 `vMAJOR.MINOR.PATCH`，例如：
- `v1.0.0` - 主要版本 1，次要版本 0，修補版本 0
- `v1.2.3` - 主要版本 1，次要版本 2，修補版本 3

## 版本號碼說明

- **MAJOR** (主要版本): 當有不相容的 API 變更時
- **MINOR** (次要版本): 當有向下相容的功能新增時
- **PATCH** (修補版本): 當有向下相容的問題修復時

## 發佈流程

### 1. 準備發佈

在發佈新版本之前，請確保：

- [ ] 所有測試通過 (`go test -v ./...`)
- [ ] 程式碼格式正確 (`gofmt -s -l .` 應該沒有輸出)
- [ ] Go 模組檔案是最新的 (`go mod tidy`)
- [ ] 更新 CHANGELOG.md（如果有的話）
- [ ] 更新 README.md 中的版本資訊（如果需要）

### 2. 建立 Git Tag

```bash
# 建立註釋標籤 (推薦)
git tag -a v1.2.3 -m "Release version v1.2.3"

# 或者建立輕量標籤
git tag v1.2.3

# 推送標籤到 GitHub
git push origin v1.2.3
```

### 3. 自動發佈

一旦推送標籤，GitHub Actions 會自動：

1. 執行完整的測試套件
2. 產生變更日誌
3. 建立 GitHub Release
4. 發佈到 Go Module Proxy

### 4. 驗證發佈

發佈後，請驗證：

- [ ] GitHub Release 已建立
- [ ] 可以透過 `go get github.com/jerry12122/gos3@v1.2.3` 安裝
- [ ] pkg.go.dev 已更新文檔

## 版本範例

### 主要版本更新 (v2.0.0)

```bash
# 不相容的 API 變更
git tag -a v2.0.0 -m "Breaking changes: Update Config struct fields"
git push origin v2.0.0
```

### 次要版本更新 (v1.1.0)

```bash
# 新增功能
git tag -a v1.1.0 -m "Add UploadMultiple method for batch uploads"
git push origin v1.1.0
```

### 修補版本更新 (v1.0.1)

```bash
# 錯誤修復
git tag -a v1.0.1 -m "Fix URL parsing bug in DeleteByURL method"
git push origin v1.0.1
```

## 預發佈版本

對於預發佈版本，使用以下格式：

```bash
git tag -a v1.0.0-alpha -m "Pre-release alpha version"
git tag -a v1.0.0-beta.1 -m "Pre-release beta 1"
git tag -a v1.0.0-rc.1 -m "Release candidate 1"
```

## 注意事項

- 版本號碼一旦發佈就不能修改
- 刪除或修改已發佈的標籤會破壞 Go 模組的完整性
- 建議在重要的變更前建立預發佈版本進行測試
