# syntax=docker/dockerfile:1

# ---- 构建阶段 ----
# provider 只用标准库 + 身份云 toolkit（无 CGO 依赖），静态编译即可
#
# 构建上下文约定：仓库根（qtfounder 单仓库布局）。
# 已无数据快照要打：创作数据接口下线，镜像只剩一个二进制。
# 用法：docker build -f src/provider/Dockerfile -t qtfounder-provider:latest .
FROM golang:1.26-alpine AS build

# 依赖代理：默认国内可达的 goproxy.cn（proxy.golang.org 在部分网络环境不可达）
# 覆盖：docker build --build-arg GOPROXY=https://proxy.golang.org,direct .
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}

WORKDIR /src

COPY src/provider/go.mod src/provider/go.sum src/provider/
RUN cd src/provider && go mod download

COPY src/provider src/provider
RUN cd src/provider && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/provider-server ./cmd/server

# ---- 运行阶段 ----
FROM alpine:3.20

RUN addgroup -S app && adduser -S -G app app
COPY --from=build /out/provider-server /usr/local/bin/provider-server

USER app
# 身份只有一个上游：身份云从 QTFOUNDER_API_BASE_URL 派生（<base>/qtcloud-auth）。
# 本服务不持密钥、不签令牌；客户端自带的 Authorization 头原样上行。
ENV QTFOUNDER_ADDR=:8080 \
    QTFOUNDER_API_BASE_URL=https://api.quanttide.com
EXPOSE 8080

ENTRYPOINT ["provider-server"]
