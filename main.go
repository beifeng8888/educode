package main

import (
	_ "educode/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"educode/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
