# ---------- Giai đoạn 1: build chương trình ----------
FROM golang:1.27-alpine AS builder
WORKDIR /src

# Tải dependency trước, để Docker lưu cache bước này (chỉ chạy lại khi go.mod/go.sum đổi)
COPY go.mod go.sum ./
RUN go mod download

# Copy code và build. CGO_ENABLED=0: tạo file chạy độc lập, không cần thư viện C
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api

# ---------- Giai đoạn 2: image nhỏ gọn chỉ chứa file chạy ----------
FROM alpine:3.22
WORKDIR /app

# Chạy bằng user thường thay vì root cho an toàn. Thư mục logs phải ghi được.
RUN adduser -D -H appuser && mkdir -p /app/logs && chown appuser /app/logs
USER appuser

COPY --from=builder /out/api /app/api

ENV GIN_MODE=release \
    PORT=8080 \
    LOG_DIR=/app/logs
EXPOSE 8080

CMD ["/app/api"]
