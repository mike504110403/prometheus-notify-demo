FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安裝 git 和 ca-certificates
RUN apk add --no-cache git ca-certificates

# 複製 go mod 檔案
COPY go.mod go.sum ./

# 下載依賴
RUN go mod download

# 複製原始碼
COPY . .

# 編譯應用程式
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o demo-app .

# 最終映像
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# 複製編譯好的二進位檔案
COPY --from=builder /app/demo-app .

# 設置時區
ENV TZ=Asia/Taipei

EXPOSE 8081

CMD ["./demo-app"]
