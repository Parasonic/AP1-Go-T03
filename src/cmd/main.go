package main

import (
    "local.com/di"
    "go.uber.org/fx"
)

func main() {
    fx.New(di.App).Run()
}