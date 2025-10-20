-- +goose Up
-- +goose StatementBegin
CREATE TABLE trade_history (
    id SERIAL PRIMARY KEY,
    grid_config_id INT NOT NULL REFERENCES grid_configs(id) ON DELETE CASCADE,
    buy_order_id INT REFERENCES grid_orders(id) ON DELETE SET NULL,
    sell_order_id INT REFERENCES grid_orders(id) ON DELETE SET NULL,
    profit DECIMAL(20,8),
    profit_percentage DECIMAL(10,4),
    fee DECIMAL(20,8),
    executed_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_trade_history_config ON trade_history(grid_config_id);
CREATE INDEX idx_trade_history_executed ON trade_history(executed_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS trade_history;
-- +goose StatementEnd

