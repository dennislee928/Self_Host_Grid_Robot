package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config 應用程式配置
type Config struct {
	Database       DatabaseConfig       `mapstructure:"database"`
	Exchanges      ExchangesConfig      `mapstructure:"exchanges"`
	Strategies     StrategiesConfig     `mapstructure:"strategies"`
	RiskManagement RiskManagementConfig `mapstructure:"risk_management"`
	Logging        LoggingConfig        `mapstructure:"logging"`
	Arbitrage      ArbitrageConfig      `mapstructure:"arbitrage"`
}

// DatabaseConfig 資料庫配置
type DatabaseConfig struct {
	Host    string `mapstructure:"host"`
	Port    int    `mapstructure:"port"`
	Name    string `mapstructure:"name"`
	User    string `mapstructure:"user"`
	SSLMode string `mapstructure:"ssl_mode"`
}

// ExchangesConfig 交易所配置
type ExchangesConfig struct {
	Binance  BinanceConfig  `mapstructure:"binance"`
	OKX      OKXConfig      `mapstructure:"okx"`
	MEXC     MEXCConfig     `mapstructure:"mexc"`
	Bybit    BybitConfig    `mapstructure:"bybit"`
	KuCoin   KuCoinConfig   `mapstructure:"kucoin"`
	GateIO   GateIOConfig   `mapstructure:"gateio"`
	Bitget   BitgetConfig   `mapstructure:"bitget"`
	BingX    BingXConfig    `mapstructure:"bingx"`
	WhiteBit WhiteBitConfig `mapstructure:"whitebit"`
	Kraken   KrakenConfig   `mapstructure:"kraken"`
}

// BinanceConfig Binance 配置
type BinanceConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// OKXConfig OKX 配置
type OKXConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// MEXCConfig MEXC 配置
type MEXCConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// BybitConfig Bybit 配置
type BybitConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// KuCoinConfig KuCoin 配置
type KuCoinConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// GateIOConfig Gate.io 配置
type GateIOConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// BitgetConfig Bitget 配置
type BitgetConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// BingXConfig BingX 配置
type BingXConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// WhiteBitConfig WhiteBit 配置
type WhiteBitConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// KrakenConfig Kraken 配置
type KrakenConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Testnet bool `mapstructure:"testnet"`
}

// StrategiesConfig 策略配置
type StrategiesConfig struct {
	Default DefaultStrategyConfig `mapstructure:"default"`
}

// DefaultStrategyConfig 預設策略配置
type DefaultStrategyConfig struct {
	GridType           string  `mapstructure:"grid_type"`
	GridCount          int     `mapstructure:"grid_count"`
	StopLoss           float64 `mapstructure:"stop_loss"`
	TakeProfit         float64 `mapstructure:"take_profit"`
	MaxDailyLoss       float64 `mapstructure:"max_daily_loss"`
	RecenterThreshold  float64 `mapstructure:"recenter_threshold"`
}

// RiskManagementConfig 風險管理配置
type RiskManagementConfig struct {
	SafetyMargin    float64 `mapstructure:"safety_margin"`
	MaxRetries      int     `mapstructure:"max_retries"`
	RetryBackoffMs  int     `mapstructure:"retry_backoff_ms"`
}

// LoggingConfig 日誌配置
type LoggingConfig struct {
	Level    string `mapstructure:"level"`
	Output   string `mapstructure:"output"`
	FilePath string `mapstructure:"file_path"`
}

// ArbitrageConfig 套利配置
type ArbitrageConfig struct {
	Enabled             bool     `mapstructure:"enabled"`
	MinSpreadPercentage float64  `mapstructure:"min_spread_percentage"`
	MinProfitAmount     float64  `mapstructure:"min_profit_amount"`
	MaxPositionSize     float64  `mapstructure:"max_position_size"`
	MaxSlippage         float64  `mapstructure:"max_slippage"`
	CheckIntervalMs     int      `mapstructure:"check_interval_ms"`
	MaxDailyLoss        float64  `mapstructure:"max_daily_loss"`
	MaxConcurrentTrades int      `mapstructure:"max_concurrent_trades"`
	EnabledExchanges    []string `mapstructure:"enabled_exchanges"`
	EnabledSymbols      []string `mapstructure:"enabled_symbols"`
}

// Load 載入配置檔案
func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// 設定環境變數前綴
	viper.SetEnvPrefix("GRID")
	viper.AutomaticEnv()

	// 讀取配置檔案
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

// GetDSN 獲取資料庫連線字串
func (c *DatabaseConfig) GetDSN(password string) string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host,
		c.Port,
		c.User,
		password,
		c.Name,
		c.SSLMode,
	)
}


