# 自託網格交易機器人 (Self-Hosted Grid Trading Bot)

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://www.docker.com)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

基於動態網格交易（DGT）策略的加密貨幣交易機器人，支援 Binance、OKX、Bitget 等主流交易所。實作論文 "Dynamic Grid Trading Strategy: From Zero Expectation to Market Outperformance" 的核心機制。

## 📋 目錄

- [核心特性](#核心特性)
- [技術架構](#技術架構)
- [快速開始](#快速開始)
- [配置說明](#配置說明)
- [部署選項](#部署選項)
- [風險警告](#風險警告)

## 🌟 核心特性

### 交易策略

#### 網格交易 (Grid Trading)

- **動態網格優化 (DGT)**: 實作論文中的網格重置與利潤再投資機制，預期年化收益 60-70%
- **多種網格類型**: 支援等差、等比、動態網格策略
- **自動重新中心化**: 當價格偏離中心 10% 時自動調整網格範圍
- **利潤再投資**: 將累積利潤自動分配到每層網格，實現複利效應

#### 跨交易所套利 (Cross-Exchange Arbitrage) 🆕

- **即時價格監控**: 並發獲取 10 個交易所的即時價格
- **自動機會識別**: 智能識別有利可圖的套利機會（最小價差 0.5%）
- **並發執行**: 同時在兩個交易所下單，降低時間窗口風險
- **MEXC 零手續費**: 利用 MEXC 0% maker 手續費最大化收益
- **風險控制**: 每日虧損限制、並發交易控制、滑點保護

詳見: [套利功能使用指南](docs/ARBITRAGE_GUIDE.md)

### 風險控制

- **5% 安全邊際**: 保留資金緩衝，防止餘額不足錯誤
- **多層風控機制**:
  - 總體停損/停利 (-5% / +15%)
  - 每日最大虧損限制 (-3%)
  - 實時餘額驗證
- **指數退避重試**: 自動處理 API 限制和網路錯誤

### 交易所支援

| 交易所 | 狀態 | Maker 費率 | Taker 費率 | 測試網 | 推薦指數 | 特色 |
|--------|------|-----------|-----------|--------|---------|------|
| **MEXC** | ✅ 已實作 | **0%** | 0.1% | ❌ | ⭐⭐⭐⭐⭐ | 零 maker 手續費，網格交易最佳選擇 |
| **Binance** | ✅ 已實作 | 0.075% | 0.075% | ✅ | ⭐⭐⭐⭐⭐ | 最大流動性，使用 BNB 支付 |
| **Bybit** | ✅ 已實作 | 0.025% | 0.075% | ✅ | ⭐⭐⭐⭐⭐ | 極高流動性，衍生品專家 |
| **OKX** | ✅ 已實作 | 0.06% | 0.08% | ✅ | ⭐⭐⭐⭐⭐ | 使用 OKB 可降低費率 |
| **KuCoin** | ✅ 已實作 | 0.1% | 0.1% | ✅ | ⭐⭐⭐⭐⭐ | API 穩定，安全認證完整 |
| **Gate.io** | ✅ 已實作 | 0.1% | 0.2% | ❌ | ⭐⭐⭐⭐ | 幣種最多，老牌交易所 |
| **Bitget** | ✅ 已實作 | 0.08% | 0.08% | ✅ | ⭐⭐⭐⭐ | 合約交易強，跟單功能 |
| **BingX** | ✅ 已實作 | 0.1% | 0.1% | ✅ | ⭐⭐⭐⭐ | 新興交易所，社交交易 |
| **WhiteBit** | ✅ 已實作 | 0.1% | 0.1% | ❌ | ⭐⭐⭐ | 歐洲市場，法幣支援強 |
| **Kraken** | ✅ 已實作 | 0.00% | 0.40% | ❌ | ⭐⭐⭐⭐ | 深度流動性，合規性最強 |

**總計**: 支援 10 個主流交易所，其中 6 個支援測試網環境

## 🏗️ 技術架構

```
Grid Trading Bot
├── Go 1.22+ (核心交易引擎)
├── PostgreSQL 16 (資料持久化)
├── GORM (ORM 框架)
├── Docker + Docker Compose (容器化)
└── Zap (結構化日誌)
```

### 專案結構

```
Self_Host_Grid_Robot/
├── cmd/trader/              # 主程式入口
├── internal/
│   ├── model/              # GORM 資料模型
│   ├── repository/         # 資料存取層
│   ├── service/            # 業務邏輯層
│   ├── exchange/           # 交易所整合
│   │   ├── binance/        # Binance 客戶端
│   │   ├── okx/            # OKX 客戶端
│   │   └── bitget/         # Bitget 客戶端
│   └── config/             # 配置管理
├── pkg/gridbot/            # 網格交易核心演算法
│   ├── dgt_strategy.go     # 動態網格策略
│   └── risk_manager.go     # 風險管理
├── database/migrations/    # SQL 遷移檔案
├── config/                 # 配置檔案
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

## 🚀 快速開始

### 前置需求

- Docker & Docker Compose
- Go 1.22+ (本地開發)
- PostgreSQL 16 (本地開發)

### 1. 克隆專案

```bash
git clone https://github.com/yourusername/Self_Host_Grid_Robot.git
cd Self_Host_Grid_Robot
```

### 2. 配置環境變數

```bash
# 複製環境變數範例
cp env.example .env

# 編輯 .env 填入您的 API 金鑰
# 注意：請勿將 .env 提交到版本控制
```

### 3. 使用 Docker 啟動（推薦）

```bash
# 建構並啟動所有服務
make docker-up

# 執行資料庫遷移
make migrate-up

# 查看日誌
make docker-logs
```

### 4. 本地開發

```bash
# 安裝依賴
make deps

# 執行資料庫遷移
make migrate-up

# 啟動應用程式
make run
```

## ⚙️ 配置說明

### 基本配置 (config/config.yaml)

```yaml
database:
  host: localhost
  port: 5432
  name: grid_trading
  
exchanges:
  binance:
    enabled: true
    testnet: true  # 開發環境建議使用測試網

strategies:
  default:
    grid_type: geometric      # arithmetic | geometric | dynamic
    grid_count: 20
    stop_loss: -0.05          # -5%
    take_profit: 0.15         # 15%
    max_daily_loss: -0.03     # -3%
    recenter_threshold: 0.10  # 10%

risk_management:
  safety_margin: 0.05  # 5% 安全邊際
```

### 環境變數

| 變數名稱 | 說明 | 必填 |
|---------|------|------|
| `DB_PASSWORD` | PostgreSQL 密碼 | ✅ |
| `BINANCE_API_KEY` | Binance API 金鑰 | 選填 |
| `BINANCE_API_SECRET` | Binance API 密鑰 | 選填 |
| `OKX_API_KEY` | OKX API 金鑰 | 選填 |
| `OKX_API_SECRET` | OKX API 密鑰 | 選填 |
| `OKX_PASSPHRASE` | OKX API Passphrase | 選填 |

## 📊 推薦交易對

基於 2025 年研究數據，以下交易對最適合網格策略：

| 交易對 | 日交易量 | 30日波動率 | 推薦網格間距 | 推薦層數 |
|--------|---------|-----------|-------------|---------|
| BTC/USDT | $35B+ | 12-18% | 0.5% | 15-20 |
| ETH/USDT | $14B+ | 15-22% | 0.7% | 12-18 |
| SOL/USDT | $800M+ | 20-25% | 1.2% | 10-15 |
| BNB/USDT | $300M+ | 8-12% | 0.4% | 15-20 |

## 🐳 部署選項

### 本地 Docker

```bash
make docker-up
```

### Cloudflare Container (推薦生產環境)

> 注意：Cloudflare Workers 不支援長時間運行的程序，建議部署到 Cloudflare Container 或其他支援容器的平台。

### VPS 部署

```bash
# 1. 安裝 Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sh get-docker.sh

# 2. 複製專案並配置
git clone <your-repo>
cd Self_Host_Grid_Robot
cp env.example .env
# 編輯 .env

# 3. 啟動服務
docker-compose up -d
```

### Fly.io / Railway

```bash
# Fly.io
fly launch
fly deploy

# Railway
railway up
```

## 🛡️ 風險警告

**⚠️ 重要聲明**

1. **投資風險**: 加密貨幣交易存在高風險，可能導致本金全部損失
2. **測試環境**: 強烈建議先在測試網環境充分測試
3. **API 權限**: 建議 API 金鑰僅開啟交易權限，禁止提現權限
4. **資金管理**: 不要投入超過您可承受損失的資金
5. **監控**: 定期監控機器人運行狀態和交易記錄
6. **程式碼審查**: 使用前請仔細審查源碼，確保符合您的需求

## 📚 學術參考

本專案基於以下研究實作：

1. **Dynamic Grid Trading Strategy: From Zero Expectation to Market Outperformance** (2024, arXiv)
   - 證明傳統網格策略數學期望值為零
   - 提出動態網格優化（DGT）機制
   - 實證年化收益率 60-70%

2. **Risk-Optimized Crypto Trading Bot** (IEEE)
   - 餘額安全邊際機制
   - 指數退避重試演算法
   - 多層風控架構

## 🛠️ 開發指南

### 執行測試

```bash
make test
make test-coverage  # 生成覆蓋率報告
```

### 程式碼檢查

```bash
make lint  # 執行 golangci-lint
make fmt   # 格式化程式碼
```

### 資料庫遷移

```bash
make migrate-up      # 執行遷移
make migrate-down    # 回滾遷移
make migrate-status  # 查看狀態
```

## 📝 待辦事項

- [x] 實作 10 個交易所客戶端（Binance, OKX, MEXC, Bybit, KuCoin, Gate.io, Bitget, BingX, WhiteBit, Kraken）
- [x] 實作跨交易所套利策略
- [ ] 加入 WebSocket 即時行情（降低延遲）
- [ ] 建立 Web 監控儀表板 (TypeScript + Next.js)
- [ ] 整合 Prometheus + Grafana 監控
- [ ] 加入回測功能
- [ ] 實作三角套利策略
- [ ] 加入通知系統 (Telegram, Email)
- [ ] 自動平倉機制（套利部分成交風險）

## 🤝 貢獻

歡迎提交 Issue 和 Pull Request！

## 📄 授權

MIT License - 詳見 [LICENSE](LICENSE) 檔案

## 📧 聯絡方式

如有問題或建議，請開啟 Issue 討論。

---

**免責聲明**: 本專案僅供學習和研究使用。使用本軟體進行交易的所有風險由使用者自行承擔。作者不對任何財務損失負責。


