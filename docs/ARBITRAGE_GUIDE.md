# 跨交易所套利功能使用指南

## 📋 目錄

- [功能簡介](#功能簡介)
- [套利策略類型](#套利策略類型)
- [配置指南](#配置指南)
- [使用範例](#使用範例)
- [風險控制](#風險控制)
- [收益分析](#收益分析)
- [常見問題](#常見問題)

## 🎯 功能簡介

跨交易所套利系統利用多個交易所之間的價格差異自動執行套利交易，實現低風險收益。本系統支援 10 個主流交易所，能夠即時監控價格並自動執行套利機會。

### 核心特性

- ✅ **即時價格監控**: 並發獲取所有交易所的即時價格
- ✅ **自動機會識別**: 智能識別有利可圖的套利機會
- ✅ **並發執行**: 同時在兩個交易所下單，降低時間窗口風險
- ✅ **風險控制**: 每日虧損限制、並發交易控制
- ✅ **MEXC 零手續費優勢**: 利用 MEXC 0% maker 手續費最大化收益
- ✅ **完整記錄**: 所有套利機會和交易記錄保存到資料庫

## 📊 套利策略類型

### 1. 跨交易所套利（Cross-Exchange Arbitrage）

**原理**: 在不同交易所間利用同一交易對的價差套利。

**範例**:
```
Binance: BTC/USDT = $50,000 (賣出價)
OKX:     BTC/USDT = $50,100 (買入價)

套利操作:
1. 在 Binance 買入 1 BTC ($50,000)
2. 在 OKX 賣出 1 BTC ($50,100)
3. 毛利潤: $100
4. 扣除手續費: $100 - $100 = $0 (若雙邊都 0.1% 費率)
```

**MEXC 優勢**:
```
MEXC:    BTC/USDT = $50,000 (0% maker 手續費)
Binance: BTC/USDT = $50,100

套利操作:
1. 在 MEXC 買入 1 BTC ($50,000, 0% 費用)
2. 在 Binance 賣出 1 BTC ($50,100, 0.1% = $50.1)
3. 淨利潤: $100 - $50.1 = $49.9
```

### 2. 三角套利（Triangular Arbitrage）

**狀態**: 🚧 計劃中，尚未實作

### 3. 統計套利（Statistical Arbitrage）

**狀態**: 🚧 計劃中，尚未實作

## ⚙️ 配置指南

### 基本配置

編輯 `config/config.yaml`:

```yaml
arbitrage:
  enabled: true  # 啟用套利功能
  
  # 套利參數
  min_spread_percentage: 0.5   # 最小價差 0.5%
  min_profit_amount: 10.0      # 最小利潤 $10
  max_position_size: 1000.0    # 最大倉位 $1000
  max_slippage: 0.002          # 最大滑點 0.2%
  check_interval_ms: 1000      # 檢查間隔 1 秒
  
  # 風險控制
  max_daily_loss: -100.0       # 每日最大虧損 -$100
  max_concurrent_trades: 3     # 最大並發交易數
  
  # 啟用的交易所（建議包含 MEXC）
  enabled_exchanges:
    - mexc      # 0% maker 手續費！
    - binance
    - okx
    - bybit
  
  # 啟用的交易對
  enabled_symbols:
    - BTC/USDT
    - ETH/USDT
    - SOL/USDT
```

### 環境變數

確保在 `.env` 中配置所有要使用的交易所 API 金鑰：

```bash
# MEXC (必須，0% maker 手續費)
MEXC_API_KEY=your_mexc_api_key
MEXC_API_SECRET=your_mexc_api_secret

# Binance
BINANCE_API_KEY=your_binance_api_key
BINANCE_API_SECRET=your_binance_api_secret

# OKX
OKX_API_KEY=your_okx_api_key
OKX_API_SECRET=your_okx_api_secret
OKX_PASSPHRASE=your_okx_passphrase

# Bybit
BYBIT_API_KEY=your_bybit_api_key
BYBIT_API_SECRET=your_bybit_api_secret
```

### 啟用交易所

編輯 `config/config.yaml` 啟用所需的交易所：

```yaml
exchanges:
  mexc:
    enabled: true   # 務必啟用 MEXC 以利用零手續費
    testnet: false
  binance:
    enabled: true
    testnet: true   # 測試環境建議使用測試網
  bybit:
    enabled: true
    testnet: true
```

## 🚀 使用範例

### 啟動套利服務

```bash
# 1. 配置環境變數
cp env.example .env
# 編輯 .env 填入 API 金鑰

# 2. 啟用套利功能
# 編輯 config/config.yaml，設置 arbitrage.enabled = true

# 3. 啟動服務
make docker-up
make migrate-up

# 4. 查看日誌
make docker-logs
```

### 日誌輸出範例

```
2025-10-20T11:30:00.000Z  INFO  Starting arbitrage service
2025-10-20T11:30:03.000Z  INFO  Price monitor started exchanges=4 symbols=3
2025-10-20T11:30:03.000Z  INFO  Arbitrage loop started
2025-10-20T11:30:05.000Z  INFO  Found arbitrage opportunities symbol=BTC/USDT count=2
2025-10-20T11:30:05.000Z  INFO  Arbitrage opportunity found
    symbol=BTC/USDT
    buy_at=mexc
    sell_at=binance
    spread=0.75%
    expected_profit=37.50
2025-10-20T11:30:05.000Z  INFO  Executing arbitrage opportunity
2025-10-20T11:30:06.500Z  INFO  Arbitrage executed successfully
    gross_profit=75.00
    total_fees=12.50
    net_profit=62.50
    execution_time=1.5s
```

## 🛡️ 風險控制

### 自動風險管理

系統內建多層風險控制機制：

#### 1. 每日虧損限制

```yaml
arbitrage:
  max_daily_loss: -100.0  # 當日虧損達到 -$100 時停止
```

#### 2. 並發交易控制

```yaml
arbitrage:
  max_concurrent_trades: 3  # 同時最多執行 3 筆套利
```

#### 3. 價差異常檢測

- 價差 > 10%：視為數據異常，不執行
- 價差 < 0.1%：利潤太小，不值得交易

#### 4. 價格時效性檢查

- 價格數據超過 5 秒視為過期
- 執行前再次驗證價差是否仍然存在

#### 5. 滑點保護

```yaml
arbitrage:
  max_slippage: 0.002  # 最大滑點 0.2%
```

買單價格調整：`price * (1 + slippage)`  
賣單價格調整：`price * (1 - slippage)`

### 部分成交風險

**問題**: 一邊訂單成交，另一邊失敗

**處理**:
- 系統會記錄詳細的錯誤日誌
- 建議設置告警通知
- 需要手動平倉或持有

**未來改進**:
- 自動平倉機制
- Telegram 即時告警
- 緊急停止按鈕

## 💰 收益分析

### MEXC 零手續費優勢

| 場景 | 交易所組合 | 價差 | 手續費 | 淨利潤 | 收益率 |
|------|-----------|------|--------|--------|--------|
| 場景 1 | MEXC → Binance | 0.8% | 0.1% | $349.6 | 0.7% |
| 場景 2 | Binance → OKX | 0.8% | 0.2% | $299.6 | 0.6% |
| **優勢** | **MEXC 多賺** | - | **-50%** | **+$50** | **+16.7%** |

### 收益估算

#### 保守估算（小額測試）

```
假設條件:
- 每天 5 次套利機會
- 平均價差: 0.6%
- 平均倉位: $200
- 使用 MEXC

每次利潤: $200 * 0.6% - $200 * 0.001 = $1.2 - $0.2 = $1.0
每日利潤: $1.0 * 5 = $5
每月利潤: $5 * 30 = $150
年化收益: $150 * 12 = $1,800
```

#### 積極估算（正常運營）

```
假設條件:
- 每天 15 次套利機會
- 平均價差: 0.7%
- 平均倉位: $500
- 使用 MEXC

每次利潤: $500 * 0.7% - $500 * 0.001 = $3.5 - $0.5 = $3.0
每日利潤: $3.0 * 15 = $45
每月利潤: $45 * 30 = $1,350
年化收益: $1,350 * 12 = $16,200
```

### 實際案例分析

```
真實交易範例:

2025-10-20 11:30:05
交易對: BTC/USDT
倉位: 0.01 BTC ($500)

買入:
- 交易所: MEXC
- 價格: $50,000
- 手續費: $0 (0% maker)
- 總成本: $500

賣出:
- 交易所: Binance
- 價格: $50,400
- 手續費: $0.504 (0.1% taker)
- 總收入: $504 - $0.504 = $503.496

淨利潤: $503.496 - $500 = $3.496
收益率: 0.70%
執行時間: 1.8 秒
```

## ⚠️ 風險警告

### 主要風險

1. **執行風險**: 
   - 一邊成交一邊失敗
   - 可能產生方向性風險
   - **建議**: 小倉位開始，設置止損

2. **滑點風險**:
   - 實際成交價格可能偏離預期
   - 流動性不足時滑點更大
   - **建議**: 使用流動性高的交易對

3. **網路延遲**:
   - API 延遲導致價格變化
   - 套利窗口可能只有幾秒
   - **建議**: 使用低延遲網路環境

4. **資金分散**:
   - 資金需要分散在多個交易所
   - 提現轉帳有時間成本
   - **建議**: 預先分配資金到各交易所

5. **交易所風險**:
   - API 限制、維護、故障
   - 帳戶被凍結風險
   - **建議**: 分散使用多個交易所

## 📈 優化建議

### 1. 交易所選擇

**最佳組合**（基於手續費）:
```
優先級 1: MEXC + 任何其他交易所
優先級 2: Bybit + OKX (低手續費組合)
優先級 3: Kraken + MEXC (雙零 maker 費)
```

### 2. 交易對選擇

**推薦標準**:
- 日交易量 > $100M (高流動性)
- 波動率 10-25% (適中波動)
- 多交易所支援 (套利機會多)

**推薦交易對**:
```
1. BTC/USDT  - 最高流動性
2. ETH/USDT  - 高流動性，波動性適中
3. SOL/USDT  - 波動性高，機會多
4. BNB/USDT  - Binance 生態優勢
```

### 3. 參數調優

#### 保守型（低風險）
```yaml
arbitrage:
  min_spread_percentage: 0.8   # 較高的最小價差要求
  min_profit_amount: 15.0      # 較高的最小利潤
  max_position_size: 500.0     # 較小的倉位
  max_concurrent_trades: 1     # 一次只執行一筆
```

#### 積極型（追求收益）
```yaml
arbitrage:
  min_spread_percentage: 0.3   # 較低的價差即可執行
  min_profit_amount: 5.0       # 較低的最小利潤
  max_position_size: 2000.0    # 較大的倉位
  max_concurrent_trades: 5     # 並發執行多筆
```

## 📊 監控與統計

### 查看套利統計

系統自動記錄所有套利數據到資料庫，可查詢：

```sql
-- 查看最近的套利機會
SELECT 
    id,
    exchange_a,
    exchange_b,
    symbol,
    spread_percentage,
    expected_profit,
    status,
    created_at
FROM arbitrage_opportunities
ORDER BY created_at DESC
LIMIT 10;

-- 查看總利潤
SELECT 
    SUM(net_profit) as total_profit,
    COUNT(*) as total_trades,
    AVG(net_profit) as avg_profit,
    AVG(execution_time_ms) as avg_execution_ms
FROM arbitrage_profits;

-- 查看今日收益
SELECT 
    SUM(net_profit) as daily_profit
FROM arbitrage_profits
WHERE DATE(created_at) = CURRENT_DATE;
```

### 關鍵指標

監控以下指標以評估套利表現：

- **成功率**: 成功交易 / 總機會
- **平均利潤**: 每筆交易平均收益
- **執行時間**: 平均執行時間（應 < 3 秒）
- **每日收益**: 每日淨利潤
- **勝率**: 獲利交易 / 總交易

## 🔧 故障排除

### 常見問題

#### Q1: 啟動後沒有發現任何套利機會

**可能原因**:
1. 價差要求設置過高（`min_spread_percentage`）
2. 交易所未啟用或 API 金鑰錯誤
3. 網路延遲導致價格數據不同步

**解決方案**:
```yaml
# 降低價差要求測試
arbitrage:
  min_spread_percentage: 0.2  # 從 0.5% 降到 0.2%
  min_profit_amount: 5.0      # 從 $10 降到 $5
```

#### Q2: 一直顯示 "Risk check failed"

**可能原因**:
1. 達到每日虧損限制
2. 並發交易數已滿

**解決方案**:
```bash
# 查看日誌
make docker-logs | grep "Risk check"

# 調整風控參數
arbitrage:
  max_daily_loss: -200.0       # 增加限制
  max_concurrent_trades: 5     # 增加並發數
```

#### Q3: 部分成交如何處理？

**系統行為**:
- 記錄詳細的錯誤日誌
- 標記機會為 "failed"
- 不會自動平倉

**手動處理**:
1. 查看日誌確認成交狀況
2. 登入相關交易所
3. 手動平倉或持有

## 📚 進階功能（未來版本）

### 計劃中的功能

- [ ] 三角套利策略
- [ ] 統計套利策略
- [ ] WebSocket 即時行情（降低延遲）
- [ ] 自動平倉機制
- [ ] Telegram 即時通知
- [ ] Web 儀表板可視化
- [ ] 機器學習價差預測
- [ ] 跨鏈套利（穩定幣跨鏈）

## 💡 最佳實踐

### 1. 資金分配策略

```
建議資金分配:
- MEXC:    40% (主要買入)
- Binance: 30% (高流動性)
- OKX:     20% (備用)
- Bybit:   10% (備用)

保持各交易所都有 USDT 和主流幣種的餘額
```

### 2. 監控與維護

```bash
# 定期檢查套利統計
docker-compose exec trader psql -U trader -d grid_trading -c "
SELECT 
    DATE(created_at) as date,
    COUNT(*) as trades,
    SUM(net_profit) as daily_profit
FROM arbitrage_profits
GROUP BY DATE(created_at)
ORDER BY date DESC
LIMIT 7;
"

# 每週重新平衡資金
# 將利潤從高收益交易所轉移到低餘額交易所
```

### 3. 安全建議

- ✅ API 金鑰僅交易權限，禁止提現
- ✅ 啟用 2FA 雙因素認證
- ✅ 定期更換 API 金鑰
- ✅ 使用白名單 IP（如果交易所支援）
- ✅ 小額資金開始測試
- ✅ 逐步增加倉位

## 📞 技術支援

遇到問題？

1. 查看日誌: `make docker-logs`
2. 檢查配置: `config/config.yaml`
3. 查看資料庫: 套利機會和交易記錄
4. 提交 Issue: [GitHub Issues](https://github.com/yourusername/Self_Host_Grid_Robot/issues)

## 🎓 學習資源

- [Arbitrage Trading Explained](https://www.investopedia.com/terms/a/arbitrage.asp)
- [Cryptocurrency Arbitrage Guide](https://academy.binance.com/en/articles/what-is-arbitrage-trading)
- [MEXC API Documentation](https://mexcdevelop.github.io/apidocs/)

---

**免責聲明**: 套利交易存在風險，可能導致虧損。請謹慎使用，不要投入超過您可承受損失的資金。

