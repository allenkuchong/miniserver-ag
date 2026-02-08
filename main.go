package main

import (
	_ "miniserver-ag/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"miniserver-ag/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
