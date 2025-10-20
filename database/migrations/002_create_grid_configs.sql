-- +goose Up
-- +goose StatementBegin
CREATE TABLE grid_configs (
    id SERIAL PRIMARY KEY,
    trading_pair_id INT NOT NULL REFERENCES trading_pairs(id) ON DELETE CASCADE,
    grid_type VARCHAR(20) NOT NULL, -- 'arithmetic' | 'geometric' | 'dynamic'
    lower_price DECIMAL(20,8) NOT NULL,
    upper_price DECIMAL(20,8) NOT NULL,
    grid_count INT NOT NULL,
    amount_per_grid DECIMAL(20,8) NOT NULL,
    grid_spacing DECIMAL(10,4),
    status VARCHAR(20) DEFAULT 'active', -- 'active' | 'paused' | 'stopped'
    stop_loss DECIMAL(10,4) DEFAULT -0.05,
    take_profit DECIMAL(10,4) DEFAULT 0.15,
    max_daily_loss DECIMAL(10,4) DEFAULT -0.03,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    CONSTRAINT check_price_range CHECK (upper_price > lower_price),
    CONSTRAINT check_grid_count CHECK (grid_count > 0),
    CONSTRAINT check_grid_type CHECK (grid_type IN ('arithmetic', 'geometric', 'dynamic'))
);

CREATE INDEX idx_grid_configs_status ON grid_configs(status);
CREATE INDEX idx_grid_configs_trading_pair ON grid_configs(trading_pair_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS grid_configs;
-- +goose StatementEnd

