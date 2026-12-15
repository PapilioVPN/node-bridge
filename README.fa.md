<div align="center" dir="rtl">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Main Node">
  </picture>
  <h1>بریج نود اصلی</h1>
  <p lang="fa">کتابخانهٔ Go برای دریافت وضعیت میزبان و هسته‌ها و مدیریت سیاست GeoIP از طریق HTTP یا gRPC.</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <strong lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</strong> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## نصب

کتابخانه را در ماژولی با Go نسخهٔ ۱٫۲۶٫۱۲ یا جدیدتر اضافه کنید. [نود اصلی نسخهٔ ۲٫۰٫۰](https://github.com/PapilioVPN/node/releases/tag/v2.0.0) را با سوکت‌های خصوصی‌اش اجرا کنید.

```sh
go get github.com/PapilioVPN/node-bridge/bridge@v1.0.0
```

## نمونهٔ استفاده

مسیر مطلق سوکت HTTP را در `PAPILIO_NODE_SOCKET` قرار دهید و مثال را اجرا کنید.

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

## مستندات

[راهنمای اتصال و GeoIP](docs/packages.md) طرز کار gRPC، مالکیت اتصال و هر سه عملیات GeoIP را توضیح می‌دهد.

## مجوز

[مجوز عمومی همگانی گنو نسخهٔ ۳](LICENSE)
