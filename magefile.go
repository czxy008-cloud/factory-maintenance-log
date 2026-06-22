// +build mage

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

const (
	binaryName = "fml-server"
	buildDir   = "build"
)

func Build() error {
	fmt.Println("正在编译项目...")

	if err := os.MkdirAll(buildDir, 0755); err != nil {
		return fmt.Errorf("创建构建目录失败: %w", err)
	}

	ldFlags := fmt.Sprintf("-s -w -X main.BuildTime=%s -X main.GoVersion=%s",
		time.Now().Format("2006-01-02_15:04:05"),
		runtime.Version(),
	)

	cmd := exec.Command("go", "build",
		"-ldflags", ldFlags,
		"-o", filepath.Join(buildDir, binaryName),
		"./cmd/server",
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("编译失败: %w", err)
	}

	fmt.Printf("编译成功: %s\n", filepath.Join(buildDir, binaryName))
	return nil
}

func Clean() error {
	fmt.Println("正在清理构建产物...")

	if err := os.RemoveAll(buildDir); err != nil {
		return fmt.Errorf("清理构建目录失败: %w", err)
	}

	fmt.Println("清理完成")
	return nil
}

func Tidy() error {
	fmt.Println("正在整理依赖...")

	cmd := exec.Command("go", "mod", "tidy")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("依赖整理失败: %w", err)
	}

	fmt.Println("依赖整理完成")
	return nil
}

func Vet() error {
	fmt.Println("正在执行静态检查...")

	cmd := exec.Command("go", "vet", "./...")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("静态检查发现问题: %w", err)
	}

	fmt.Println("静态检查通过")
	return nil
}

func Test() error {
	fmt.Println("正在运行测试...")

	cmd := exec.Command("go", "test", "-v", "-cover", "./...")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("测试失败: %w", err)
	}

	fmt.Println("测试通过")
	return nil
}

func Run() error {
	if err := Build(); err != nil {
		return err
	}

	fmt.Println("正在启动服务...")

	cmd := exec.Command(filepath.Join(buildDir, binaryName))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
