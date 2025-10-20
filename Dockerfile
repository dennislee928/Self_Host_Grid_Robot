# 多階段構建 - 建構階段
FROM golang:1.22-alpine AS builder

# 安裝必要工具
RUN apk add --no-cache git make

WORKDIR /app

# 複製 go mod 檔案並下載依賴
COPY go.mod go.sum ./
RUN go mod download

# 複製源碼
COPY . .

# 編譯應用程式
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /trader ./cmd/trader

# 執行階段
FROM alpine:latest

# 安裝 CA 證書和時區資料
RUN apk --no-cache add ca-certificates tzdata

# 建立非 root 用戶
RUN addgroup -g 1000 trader && \
    adduser -D -u 1000 -G trader trader

WORKDIR /home/trader

# 從建構階段複製編譯好的二進制檔案
COPY --from=builder /trader .

# 複製配置檔案
COPY --chown=trader:trader config/config.yaml ./config/

# 建立日誌目錄
RUN mkdir -p logs && chown -R trader:trader logs

# 切換到非 root 用戶
USER trader

# 健康檢查（可選）
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD pgrep trader || exit 1

# 執行應用程式
CMD ["./trader"]


