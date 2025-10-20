# 🚀 快速開始指南

## 3 分鐘啟動 Grid Trading Bot

### 前置需求

- ✅ Docker & Docker Compose
- ✅ 至少一個交易所的 API 金鑰

---

## 選項 A: 網格交易（推薦新手）

適合震盪市場，穩定收益。

### 步驟 1: 克隆專案

```bash
git clone https://github.com/yourusername/Self_Host_Grid_Robot.git
cd Self_Host_Grid_Robot
```

### 步驟 2: 配置環境變數

```bash
# 複製環境變數範例
cp env.example .env

# 編輯 .env，填入 Binance 測試網 API 金鑰
# 獲取測試網金鑰: https://testnet.binance.vision/
```

```bash
# .env 範例
DB_PASSWORD=my_secure_password_123

BINANCE_API_KEY=your_testnet_api_key
BINANCE_API_SECRET=your_testnet_api_secret
```

### 步驟 3: 啟動服務

```bash
# 啟動 Docker 容器
make docker-up

# 執行資料庫遷移
make migrate-up

# 查看日誌
make docker-logs
```

### 步驟 4: 建立網格（暫時手動）

```bash
# 連接到資料庫
docker-compose exec postgres psql -U trader -d grid_trading

# 建立交易對
INSERT INTO trading_pairs (exchange, symbol, base_asset, quote_asset, min_quantity, price_precision)
VALUES ('binance', 'BTCUSDT', 'BTC', 'USDT', 0.00001, 2);

# 建立網格配置
INSERT INTO grid_configs (trading_pair_id, grid_type, lower_price, upper_price, grid_count, amount_per_grid)
VALUES (1, 'geometric', 45000, 55000, 20, 0.001);

# 退出
\q
```

**完成！** 網格交易開始運行 🎉

---

## 選項 B: 跨交易所套利（追求高收益）

適合任何市場，利用 MEXC 零手續費。

### 步驟 1-2: 同選項 A

### 步驟 3: 配置多個交易所

```bash
# .env 配置多個交易所
MEXC_API_KEY=your_mexc_api_key
MEXC_API_SECRET=your_mexc_api_secret

BINANCE_API_KEY=your_binance_api_key
BINANCE_API_SECRET=your_binance_api_secret

OKX_API_KEY=your_okx_api_key
OKX_API_SECRET=your_okx_api_secret
OKX_PASSPHRASE=your_okx_passphrase
```

### 步驟 4: 啟用套利

編輯 `config/config.yaml`:

```yaml
exchanges:
  mexc:
    enabled: true    # 啟用 MEXC
    testnet: false
  binance:
    enabled: true
    testnet: true

arbitrage:
  enabled: true      # 啟用套利！
  min_spread_percentage: 0.5
  min_profit_amount: 10.0
  enabled_exchanges:
    - mexc
    - binance
  enabled_symbols:
    - BTC/USDT
    - ETH/USDT
```

### 步驟 5: 啟動

```bash
make docker-up
make migrate-up
make docker-logs  # 查看套利日誌
```

**完成！** 套利系統開始運行 🎉

---

## 驗證運行

### 查看日誌

```bash
# 即時日誌
make docker-logs

# 應該看到:
# ✅ "Binance client initialized"
# ✅ "MEXC client initialized (0% maker fee)"
# ✅ "Price monitor started"
# ✅ "Arbitrage loop started"
```

### 查看資料庫

```bash
# 查看套利機會
docker-compose exec postgres psql -U trader -d grid_trading -c "SELECT * FROM arbitrage_opportunities ORDER BY created_at DESC LIMIT 5;"

# 查看利潤
docker-compose exec postgres psql -U trader -d grid_trading -c "SELECT SUM(net_profit) as total_profit FROM arbitrage_profits;"
```

---

## 🎯 下一步

### 小額測試（重要！）

1. **測試網測試** (1-2 天)
   - 使用 Binance/Bybit 測試網
   - 觀察系統運行
   - 檢查日誌無錯誤

2. **小額真實環境** ($50-100)
   - MEXC + Binance 各 $50
   - 監控 3-7 天
   - 記錄所有交易

3. **逐步增加** ($500-1000)
   - 確認穩定收益後
   - 增加到 $500-1000
   - 啟用更多交易對

### 優化設定

```yaml
# 保守型（推薦開始）
arbitrage:
  min_spread_percentage: 0.8
  min_profit_amount: 15.0
  max_position_size: 500.0
  max_concurrent_trades: 1

# 積極型（測試穩定後）
arbitrage:
  min_spread_percentage: 0.4
  min_profit_amount: 8.0
  max_position_size: 2000.0
  max_concurrent_trades: 3
```

---

## ⚠️ 重要提醒

1. **API 權限**: 只開啟交易權限，禁止提現
2. **2FA**: 務必啟用雙因素認證
3. **小額開始**: 不要一開始就投入大額資金
4. **監控**: 定期查看日誌和資料庫記錄
5. **備份**: 定期備份 .env 和配置檔案

---

## 📞 需要幫助？

### 常見問題

**Q: 如何停止服務？**
```bash
make docker-down
```

**Q: 如何重啟服務？**
```bash
make docker-down
make docker-up
```

**Q: 如何查看所有容器狀態？**
```bash
docker-compose ps
```

**Q: 如何進入容器內部？**
```bash
docker-compose exec trader sh
```

### 詳細文檔

- 📖 [完整 README](README.md)
- 📖 [套利功能指南](docs/ARBITRAGE_GUIDE.md)
- 📖 [專案總結](FINAL_SUMMARY.md)
- 📖 [貢獻指南](CONTRIBUTING.md)

---

## 🎊 恭喜！

您已成功啟動 Grid Trading Bot！

**接下來**:
1. ✅ 監控運行 24 小時
2. ✅ 檢查交易記錄
3. ✅ 調整參數優化
4. ✅ 逐步增加資金

**祝交易順利！** 🚀💰

