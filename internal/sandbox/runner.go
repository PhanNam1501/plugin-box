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

func Run(cfg Config) error {
	readyRead, readyWrite, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("craete ready pipe: %w", err)
	}
	defer readyRead.Close()

	goRead, goWrite, err := os.Pipe()
	if err != nil {
		readyWrite.Close()
		return fmt.Errorf("create go pipe: %w", err)
	}
	defer goWrite.Close()

	cmd := exec.Command(
		cfg.ShimPath,
		"--rootfs", cfg.RootFS,
		"--plugin", cfg.PluginPath,
		"--ready-fd", "3",
		"--go-fd", "4",
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.ExtraFiles = []*os.File{readyWrite, goRead}

	if err := cmd.Start(); err != nil {
		readyWrite.Close()
		goRead.Close()
		return fmt.Errorf("start shim: %w", err)
	}

	readyWrite.Close()
	goRead.Close()

	buf := make([]byte, 1)
	n, err := readyRead.Read(buf)
	if err != nil || n != 1 || buf[0] != 'R' {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return fmt.Errorf("wait for ready 'R' failed (n=%d, byte=%q): %w", n, buf, err)
	}

	log.Printf("[parent] received 'R' from shim (pid=%d)", cmd.Process.Pid)

	if _, err := goWrite.Write([]byte{'G'}); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return fmt.Errorf("send go 'G' failed: %w", err)
	}

	log.Printf("[parent] sent 'G' to shim (pid=%d)", cmd.Process.Pid)

	readyRead.Close()
	goWrite.Close()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("sandbox exited with error: %w", err)
	}
	return nil
}
