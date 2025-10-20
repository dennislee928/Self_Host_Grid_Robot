-- +goose Up
-- +goose StatementBegin
CREATE TABLE balance_snapshots (
    id SERIAL PRIMARY KEY,
    exchange VARCHAR(20) NOT NULL,
    asset VARCHAR(10) NOT NULL,
    free DECIMAL(20,8) NOT NULL,
    locked DECIMAL(20,8) NOT NULL,
    total DECIMAL(20,8) NOT NULL,
    snapshot_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_balance_snapshots_exchange ON balance_snapshots(exchange);
CREATE INDEX idx_balance_snapshots_asset ON balance_snapshots(asset);
CREATE INDEX idx_balance_snapshots_time ON balance_snapshots(snapshot_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS balance_snapshots;
-- +goose StatementEnd

