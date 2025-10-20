-- +goose Up
-- +goose StatementBegin
CREATE TABLE trading_pairs (
    id SERIAL PRIMARY KEY,
    exchange VARCHAR(20) NOT NULL,
    symbol VARCHAR(20) NOT NULL,
    base_asset VARCHAR(10) NOT NULL,
    quote_asset VARCHAR(10) NOT NULL,
    min_quantity DECIMAL(20,8),
    price_precision INT,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(exchange, symbol)
);

CREATE INDEX idx_trading_pairs_exchange ON trading_pairs(exchange);
CREATE INDEX idx_trading_pairs_symbol ON trading_pairs(symbol);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS trading_pairs;
-- +goose StatementEnd

