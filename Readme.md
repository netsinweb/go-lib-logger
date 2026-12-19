# go-lib-logger(logger)

## Description

- go-loggerモジュール(loggerパッケージ)はslogの設定を行います。
- 現状ではTextHandlerのみを使用しています。
- ログは設定で渡したパス/ファイルに出力されます。
- 設定に必要な情報はConfig構造体を使い、Setup()メソッドの引数として渡します。

## Usage

~~~sh
go get github.com/netsinweb/go-lib-logger@v1.0.0
~~~

## Config

- Path string `json:"Path"` ex) "./log"
-	File string `json:"File"` ex) "application.log"

## Example

~~~go
package main

import (
	"flag"
	"log/slog"
	"os"

	"github.com/netsinweb/go-lib-configloader"
	"github.com/netsinweb/go-lib-logger"
)

type config struct {
	Web WebConfig       `json:"Web"`
	Log logger.Config   `json:"Log"`
}

func main() {
	// Flag
	conf := flag.String("conf", "", "Config file path (ex: \"config.json\")")
	flag.Parse()

	// Config
	appConfig, err := configloader.Load[config](*conf)
	if err != nil {
		slog.Error("Failed to load configuration", slog.String("Error", err.Error()))
		os.Exit(1)
	}

	// Logger
	logCloser, err := logger.Setup(appConfig.Log)
	if err != nil {
		slog.Error("Failed to setup logger", slog.String("Error", err.Error()))
		os.Exit(1)
	}
	defer logCloser.Close()

	// 以降slogを使ってログを出力する
}
~~~
