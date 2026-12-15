<div align="center" dir="ltr">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Main Node">
  </picture>
  <h1>Main Node Bridge</h1>
  <p lang="en">A Go library for PapilioVPN Main Node. Read host and engine status and manage GeoIP policy over HTTP or gRPC.</p>
  <p align="center">
    <strong lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</strong> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Installation

Add the library to a Go 1.26.12 or newer module. Run [Main Node v2.0.0](https://github.com/PapilioVPN/node/releases/tag/v2.0.0) with its private sockets.

```sh
go get github.com/PapilioVPN/node-bridge/bridge@v1.0.0
```

## Usage Example

Set `PAPILIO_NODE_SOCKET` to the absolute path of the HTTP socket, then run the example.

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

## Documentation

[Connections and GeoIP](docs/packages.md) covers gRPC, connection ownership, and all three GeoIP operations.

## License

[GNU General Public License version 3](LICENSE)
