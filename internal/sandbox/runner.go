package sandbox

import (
	"fmt"
	"log"
	"os"
	"os/exec"
)

type Config struct {
	ShimPath   string
	RootFS     string
	PluginPath string
}

func Run(config Config) {
	readyRead, readyWrite, err := os.Pipe()
}