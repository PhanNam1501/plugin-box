package main

import (
	"flag"
	"log"

	"github.com/PhanNam1501/plugin-box/internal/sandbox"
)

func main() {
	pluginPath := flag.String("plugin", "", "Path to static plugin binary")
	shimPath := flag.String("shim", "./bin/sandbox-shim", "Path to C shim binary")
	rootfsPath := flag.String("rootfs", "./rootfs", "Path to rootfs directory")
	flag.Parse()

	if *pluginPath == "" {
		log.Fatal("missing required flag: --plugin")
	}

	cfg := sandbox.Config{
		ShimPath:   *shimPath,
		RootFS:     *rootfsPath,
		PluginPath: *pluginPath,
	}

	if err := sandbox.Run(cfg); err != nil {
		log.Fatalf("[worker] failed: %v", err)
	}
}
