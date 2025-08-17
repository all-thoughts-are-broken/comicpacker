package config

import (
	"comicpacker/internal/utils"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Args 命令行参数结构
type Args struct {
	Input    string
	Output   string
	Password string
}

// ParseCommandLine 解析命令行参数
func ParseCommandLine() Args {
	help := flag.Bool("h", false, "显示帮助信息")
	input := flag.String("i", "", "要合成 PDF 的文件夹")
	output := flag.String("o", "", "输出 PDF 路径")
	password := flag.String("p", "", "PDF 密码（可选）")

	flag.Parse()

	if *help {
		flag.Usage()
		os.Exit(0)
	}

	return Args{
		Input:    *input,
		Output:   *output,
		Password: *password,
	}
}

// ProcessPaths 处理路径参数
func ProcessPaths(args *Args) {
	// 统一为POSIX格式处理
	normalizedInput := filepath.ToSlash(filepath.Clean(args.Input))
	normalizedOutput := filepath.ToSlash(filepath.Clean(args.Output))

	// 处理用户目录扩展
	if strings.HasPrefix(normalizedInput, "~/") {
		home, _ := os.UserHomeDir()
		normalizedInput = filepath.ToSlash(filepath.Join(home, normalizedInput[2:]))
	}

	// 根据当前操作系统调整路径格式
	if runtime.GOOS == "windows" {
		args.Input = filepath.FromSlash(normalizedInput)
		args.Output = filepath.FromSlash(normalizedOutput)
	} else {
		args.Input = normalizedInput
		args.Output = normalizedOutput
	}

	utils.LogInfo("路径处理完成",
		utils.Str("input", args.Input),
		utils.Str("output", args.Output))
}
