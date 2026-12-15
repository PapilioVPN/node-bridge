<div align="center" dir="ltr">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Main Node">
  </picture>
  <h1>主节点桥接库</h1>
  <p lang="zh-CN">PapilioVPN 主节点的 Go 库，通过 HTTP 或 gRPC 查询主机和引擎状态并管理 GeoIP 策略。</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <strong lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</strong>
  </p>
</div>

## 安装

将库添加到使用 Go 1.26.12 或更高版本的模块中。使用私有套接字启动 [主节点 v2.0.0](https://github.com/PapilioVPN/node/releases/tag/v2.0.0)。

```sh
go get github.com/PapilioVPN/node-bridge/bridge@v1.0.0
```

## 用法示例

将 HTTP 套接字的绝对路径设置为 `PAPILIO_NODE_SOCKET`，然后运行示例。

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/PapilioVPN/node-bridge/bridge"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := bridge.New(os.Getenv("PAPILIO_NODE_SOCKET"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.CloseIdleConnections()

	info, err := client.Info(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s · %s\n", info.NodeVersion, info.Hostname)
}
```

```sh
PAPILIO_NODE_SOCKET=/run/papiliovpn-node/host.sock go run .
```

## 文档

[连接和 GeoIP 指南](docs/packages.md) 介绍 gRPC、连接管理以及全部三项 GeoIP 操作。

## 许可证

[GNU 通用公共许可证第 3 版](LICENSE)
