-- +goose Up
-- +goose StatementBegin
CREATE TABLE grid_orders (
    id SERIAL PRIMARY KEY,
    grid_config_id INT NOT NULL REFERENCES grid_configs(id) ON DELETE CASCADE,
    exchange_order_id VARCHAR(100),
    price DECIMAL(20,8) NOT NULL,
    quantity DECIMAL(20,8) NOT NULL,
    side VARCHAR(10) NOT NULL, -- 'buy' | 'sell'
    status VARCHAR(20) NOT NULL, -- 'pending' | 'filled' | 'cancelled' | 'failed'
    filled_at TIMESTAMP,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    CONSTRAINT check_side CHECK (side IN ('buy', 'sell')),
    CONSTRAINT check_status CHECK (status IN ('pending', 'filled', 'cancelled', 'failed'))
);

CREATE INDEX idx_grid_orders_config ON grid_orders(grid_config_id);
CREATE INDEX idx_grid_orders_status ON grid_orders(status);
CREATE INDEX idx_grid_orders_exchange_id ON grid_orders(exchange_order_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS grid_orders;
-- +goose StatementEnd

