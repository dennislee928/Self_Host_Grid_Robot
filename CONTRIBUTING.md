# 貢獻指南

感謝您對 Grid Trading Bot 專案的興趣！我們歡迎各種形式的貢獻。

## 如何貢獻

### 回報問題

如果您發現 bug 或有功能建議，請：

1. 檢查 [Issues](https://github.com/yourusername/Self_Host_Grid_Robot/issues) 確認問題尚未被回報
2. 建立新的 Issue，並提供詳細資訊：
   - Bug: 重現步驟、預期行為、實際行為、環境資訊
   - 功能建議: 使用場景、預期效果

### 提交程式碼

1. **Fork 專案**
   ```bash
   git clone https://github.com/yourusername/Self_Host_Grid_Robot.git
   cd Self_Host_Grid_Robot
   ```

2. **建立功能分支**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **開發與測試**
   - 遵循 Go 編碼規範
   - 撰寫單元測試
   - 確保所有測試通過：`make test`
   - 執行程式碼檢查：`make lint`

4. **提交變更**
   ```bash
   git add .
   git commit -m "feat: 簡短描述您的變更"
   ```

   Commit 訊息格式：
   - `feat:` 新功能
   - `fix:` Bug 修復
   - `docs:` 文檔更新
   - `style:` 程式碼格式調整
   - `refactor:` 重構
   - `test:` 測試相關
   - `chore:` 建構流程或輔助工具變動

5. **推送到您的 Fork**
   ```bash
   git push origin feature/your-feature-name
   ```

6. **建立 Pull Request**
   - 清楚描述變更內容
   - 關聯相關的 Issue
   - 確保 CI 測試通過

## 開發環境設置

```bash
# 安裝依賴
make deps

# 啟動開發環境
docker-compose up -d postgres
make migrate-up

# 執行程式
make run

# 執行測試
make test

# 程式碼檢查
make lint
```

## 程式碼規範

- 遵循 [Effective Go](https://golang.org/doc/effective_go.html)
- 使用 `gofmt` 格式化程式碼
- 使用有意義的變數和函數名稱
- 添加適當的註釋，特別是複雜邏輯
- 保持函數簡短且單一職責

## 測試要求

- 所有新功能必須包含單元測試
- 測試覆蓋率應維持在 70% 以上
- 關鍵路徑（交易邏輯、風控）必須有完整測試

## Pull Request 檢查清單

- [ ] 程式碼遵循專案規範
- [ ] 已添加或更新測試
- [ ] 所有測試通過
- [ ] 已更新相關文檔
- [ ] Commit 訊息清楚明確
- [ ] 已在本地測試功能

## 需要幫助？

如有任何問題，歡迎在 Issue 中提問或加入討論。

## 授權

提交程式碼即表示您同意以 MIT 授權釋出您的貢獻。


