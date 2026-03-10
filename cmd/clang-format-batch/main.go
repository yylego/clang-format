// clang-format-batch: Protocol Buffers and C/C++ batch file formatting agent
// Provides batch formatting workflow with multiple file types in projects
// Supports project-wide batch formatting with customizable extension sets
// Requires Git repo context and validates environment before formatting
//
// Key Features:
// - Git repo validation to ensure safe operation context
// - Supports .proto, .c, .cpp, .h and other C/C++ extensions
// - Recursive file navigation with hidden path skipping
// - Configurable formatting styles based on Google conventions
//
// clang-format-batch: Protocol Buffers 和 C/C++ 批量文件格式化工具
// 为项目中的多种文件类型提供批量格式化工作流程
// 支持项目范围的批量格式化，可自定义扩展名列表
// 需要 Git 仓库上下文并在格式化前验证环境
//
// 主要特性：
// - Git 仓库验证以确保安全的操作上下文
// - 支持 .proto、.c、.cpp、.h 和其他 C/C++ 扩展名
// - 递归文件遍历并跳过隐藏路径
// - 基于 Google 标准的可配置格式化样式
package main

import (
	"os"
	"strings"

	"github.com/yylego/clang-format/clangformat"
	"github.com/yylego/clang-format/protoformat"
	"github.com/spf13/cobra"
	"github.com/yylego/erero"
	"github.com/yylego/must"
	"github.com/yylego/osexec"
	"github.com/yylego/rese"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

func main() {
	// Get current working path as default project root
	// 获取当前工作路径作为默认项目根目录
	projectPath := rese.C1(os.Getwd())
	zaplog.LOG.Debug("working path", zap.String("path", projectPath))

	// Command line flags
	// 命令行标志
	var extensionsFlag string

	// Create and configure root command
	// 创建并配置根命令
	rootCmd := &cobra.Command{
		Use:   "clang-format-batch",
		Short: "Batch file formatting agent using clang-format",
		Long:  "clang-format-batch handles formatting of multiple file types with specified extensions using clang-format",
		Run: func(cmd *cobra.Command, args []string) {
			// Parse and validate extensions from comma-separated flag
			// 从逗号分隔的标志解析并验证扩展名
			var extensions []string
			for _, extension := range strings.Split(extensionsFlag, ",") {
				// Remove leading and trailing whitespace
				// 移除前后空白字符
				extension = strings.TrimSpace(extension)
				if extension == "" {
					continue
				}

				// Ensure extension starts with dot
				// 确保扩展名以点开头
				if !strings.HasPrefix(extension, ".") {
					extension = "." + extension
				}
				extensions = append(extensions, extension)
			}

			// Validate that at least one extension is provided
			// 验证至少提供了一个扩展名
			if len(extensions) == 0 {
				cmd.PrintErrln("ERROR: no valid extensions provided. Use --extensions to set file extensions.")
				os.Exit(1)
			}

			// Create execution config with project path
			// 创建带项目路径的执行配置
			execConfig := osexec.NewExecConfig().WithPath(projectPath)

			// Confirm that the current path is inside a Git project
			// 验证当前路径在 Git 项目中
			output, err := execConfig.Exec("git", "rev-parse", "--is-inside-work-tree")
			if err != nil {
				cmd.PrintErrln(erero.WithMessage(err, "wrong when execute 'git rev-parse --is-inside-work-tree'"))
				os.Exit(1)
			}

			// Check git command output indicates we are in a Git repo
			// 检查 git 命令输出表明我们在 Git 仓库中
			if strings.TrimSpace(string(output)) != "true" {
				cmd.PrintErrln("ERROR: not inside a Git project. Please run this command from within a Git project.")
				os.Exit(1)
			}

			// Process each extension with matching formatting logic
			// 使用匹配的格式化器处理每个扩展名
			for _, extension := range extensions {
				switch extension {
				case ".proto":
					// Format Protocol Buffer files using protoformat package
					// 使用 protoformat 包格式化 Protocol Buffer 文件
					must.Done(protoformat.FormatProject(execConfig, projectPath, protoformat.NewStyle()))
				case ".c", ".cpp", ".cxx", ".cc", ".h", ".hpp", ".hxx":
					// Format C/C++ files using clangformat package
					// 使用 clangformat 包格式化 C/C++ 文件
					must.Done(clangformat.FormatProject(execConfig, projectPath, extension, clangformat.NewStyle()))
				default:
					// Warn about unsupported extensions and skip them
					// 警告不支持的扩展名并跳过
					cmd.PrintErrln("Warning: unsupported extension '" + extension + "', skipping")
				}
			}
		},
	}

	// Add flags
	// 添加标志
	rootCmd.Flags().StringVarP(&extensionsFlag, "extensions", "e", "", "comma-separated file extensions (e.g., .proto,.c,.cpp,.h)")

	// Execute the CLI application
	// 执行 CLI 应用程序
	must.Done(rootCmd.Execute())
}
