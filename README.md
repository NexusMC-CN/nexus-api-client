# Nexus API Client

NexusMC 开放中心开发包，提供 TypeScript（ESM）和 Go 客户端，通过 API 网关访问 Platform v1 HTTP API。

## 安装

在使用 SDK 的项目中安装对应客户端。

**TypeScript**

```sh
npm install @nexusmc-cn/nexus-api-client@0.1.0
```

**Go**

```sh
go get github.com/NexusMC-CN/nexus-api-client/sdk/go@v0.1.0
```

Go 项目需要自己的 `go.mod`。用法见 [TypeScript README](sdk/npm/README.md) 和 [Go README](sdk/go/README.md)。

本地网关的默认地址为 `http://127.0.0.1:4520`。部署时使用接口参考列出的 API 网关 origin，路径由客户端拼接。

## 独立构建与验证

使用 Node.js 及 pnpm 版本见 `package.json`，Go 版本见 `sdk/go/go.mod`。在仓库根目录运行以下命令。

```sh
pnpm --dir sdk/npm install --frozen-lockfile
pnpm build
pnpm test
pnpm sdk:check
```

`pnpm sdk:check` 验证 npm tarball 的文件清单、独立安装与类型声明，并运行 Go 的 `vet` 和模块校验。Go SDK 的版本标签使用 `sdk/go/vX.Y.Z` 格式。

## API 覆盖范围

两套 SDK 提供 `/v1/site`、`/v1/personal`、`/v1/oauth2` 和 `/v1/bots` 下的 78 个 HTTP 操作，涵盖公开内容、个人内容管理、应用授权及机器人事件查询和回复。机器人事件流使用独立的 WebSocket 接口。

[契约测试快照](contract/platform-v1.json) 保存各操作的标识、HTTP 方法、公开路径和认证模式。测试用它分别核对两套客户端。维护者新增或修改 SDK 操作时，应以 `forum-web` 的 Platform v1 网关契约为准，同步更新快照及其 `sourceRevision`。

## 许可证

SDK 源码采用 [MIT 许可证](LICENSE)。
