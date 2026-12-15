<div align="center" dir="ltr">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Main Node">
  </picture>
  <h1>Мост основного узла</h1>
  <p lang="ru">Библиотека Go для получения состояния хоста и движков и управления политикой GeoIP по HTTP или gRPC.</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <strong lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</strong> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Установка

Добавьте библиотеку в модуль с Go 1.26.12 или новее. Запустите [Main Node v2.0.0](https://github.com/PapilioVPN/node/releases/tag/v2.0.0) с его закрытыми сокетами.

```sh
go get github.com/PapilioVPN/node-bridge/bridge@v1.0.0
```

## Пример использования

Укажите абсолютный путь к HTTP-сокету в `PAPILIO_NODE_SOCKET` и запустите пример.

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

## Документация

[Подключение и GeoIP](docs/packages.md) описывает gRPC, управление соединением и все три операции GeoIP.

## Лицензия

[GNU General Public License версии 3](LICENSE)
