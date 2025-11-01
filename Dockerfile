# 构建阶段
FROM golang:1.24-alpine AS builder
# 设置国内镜像源和关闭校验
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=off


WORKDIR /app

# 复制go模块文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从构建阶段复制二进制文件
COPY --from=builder /app/main .

# 暴露端口
EXPOSE 1024

# 运行应用
CMD ["./main"]
