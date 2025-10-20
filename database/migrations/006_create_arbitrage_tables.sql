-- +goose Up
-- +goose StatementBegin
-- 套利機會記錄表
CREATE TABLE arbitrage_opportunities (
    id SERIAL PRIMARY KEY,
    type VARCHAR(20) NOT NULL,  -- 'cross_exchange', 'triangular', 'statistical'
    exchange_a VARCHAR(20) NOT NULL,
    exchange_b VARCHAR(20),  -- 跨交易所時使用
    symbol VARCHAR(20) NOT NULL,
    price_a DECIMAL(20,8) NOT NULL,
    price_b DECIMAL(20,8),
    spread_percentage DECIMAL(10,4) NOT NULL,
    expected_profit DECIMAL(20,8),
    status VARCHAR(20) DEFAULT 'identified',  -- 'identified', 'executing', 'completed', 'failed'
    created_at TIMESTAMP DEFAULT NOW(),
    executed_at TIMESTAMP,
    completed_at TIMESTAMP,
    CONSTRAINT check_arb_type CHECK (type IN ('cross_exchange', 'triangular', 'statistical')),
    CONSTRAINT check_arb_status CHECK (status IN ('identified', 'executing', 'completed', 'failed'))
);

-- 套利交易記錄表
CREATE TABLE arbitrage_trades (
    id SERIAL PRIMARY KEY,
    opportunity_id INT REFERENCES arbitrage_opportunities(id) ON DELETE CASCADE,
    exchange VARCHAR(20) NOT NULL,
    order_id VARCHAR(100),
    side VARCHAR(10) NOT NULL,  -- 'buy' or 'sell'
    symbol VARCHAR(20) NOT NULL,
    price DECIMAL(20,8) NOT NULL,
    quantity DECIMAL(20,8) NOT NULL,
    fee DECIMAL(20,8),
    status VARCHAR(20) NOT NULL,
    executed_at TIMESTAMP DEFAULT NOW(),
    CONSTRAINT check_arb_trade_side CHECK (side IN ('buy', 'sell'))
);

-- 套利利潤統計表
CREATE TABLE arbitrage_profits (
    id SERIAL PRIMARY KEY,
    opportunity_id INT REFERENCES arbitrage_opportunities(id) ON DELETE CASCADE,
    gross_profit DECIMAL(20,8),
    total_fees DECIMAL(20,8),
    net_profit DECIMAL(20,8),
    profit_percentage DECIMAL(10,4),
    execution_time_ms INT,  -- 執行時間（毫秒）
    created_at TIMESTAMP DEFAULT NOW()
);

-- 索引
CREATE INDEX idx_arb_opportunities_status ON arbitrage_opportunities(status);
CREATE INDEX idx_arb_opportunities_created ON arbitrage_opportunities(created_at);
CREATE INDEX idx_arb_opportunities_type ON arbitrage_opportunities(type);
CREATE INDEX idx_arb_opportunities_exchanges ON arbitrage_opportunities(exchange_a, exchange_b);
CREATE INDEX idx_arb_trades_opportunity ON arbitrage_trades(opportunity_id);
CREATE INDEX idx_arb_trades_exchange ON arbitrage_trades(exchange);
CREATE INDEX idx_arb_profits_opportunity ON arbitrage_profits(opportunity_id);
CREATE INDEX idx_arb_profits_created ON arbitrage_profits(created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS arbitrage_profits;
DROP TABLE IF EXISTS arbitrage_trades;
DROP TABLE IF EXISTS arbitrage_opportunities;
-- +goose StatementEnd

