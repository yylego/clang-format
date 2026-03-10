// Package clangformat: Clang-Format execution engine in Go applications
// Provides smart encapsulation of clang-format CLI with structured configuration
// Supports both preview and in-place file formatting operations
// Features customizable formatting styles with JSON-based configuration
//
// clangformat: Go 应用中的 Clang-Format 执行引擎
// 为 clang-format CLI 提供智能封装，支持结构化配置
// 支持预览模式和直接文件格式化操作
// 提供基于 JSON 配置的可自定义格式化样式
package clangformat

import (
	"os"

	"github.com/yylego/clang-format/internal/utils"
	"github.com/yylego/erero"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/osexec"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// Style represents the configuration structure of clang-format styling options
// Contains formatting settings that manage code appearance and alignment
// JSON struct tags must match exact clang-format CLI option names
// Example: -style="{BasedOnStyle: Google, IndentWidth: 4, ColumnLimit: 0, AlignConsecutiveAssignments: true}"
//
// Available Base Styles:
// - "Google" - Google C++ Style Guide (default, 2-space indent)
// - "LLVM" - LLVM code conventions (4-space indent)
// - "Chromium" - Chromium project style
// - "Mozilla" - Mozilla style guide
// - "WebKit" - WebKit style guide
//
// Style 代表 clang-format 样式选项的配置结构
// 包含管理代码外观和对齐的格式化设置
// JSON 标签必须与 clang-format CLI 选项名称完全匹配
// 示例: -style="{BasedOnStyle: Google, IndentWidth: 4, ColumnLimit: 0, AlignConsecutiveAssignments: true}"
//
// 可用的基础样式：
// - "Google" - Google C++ 风格指南（默认，2 空格缩进）
// - "LLVM" - LLVM 编码规范（4 空格缩进）
// - "Chromium" - Chromium 项目风格
// - "Mozilla" - Mozilla 风格指南
// - "WebKit" - WebKit 风格指南
type Style struct {
	BasedOnStyle                string `json:"BasedOnStyle"`                // Base style template (Google, LLVM, etc.) // 基础样式模板 (Google, LLVM 等)
	IndentWidth                 int    `json:"IndentWidth"`                 // Count of spaces in indentation (common: 2 and 4) // 缩进空格数（常见：2 和 4）
	ColumnLimit                 int    `json:"ColumnLimit"`                 // Maximum line length setting // 最大行长度设置
	AlignConsecutiveAssignments bool   `json:"AlignConsecutiveAssignments"` // Align assignments at assignment signs // 在赋值符号处对齐赋值
}

// NewStyle creates a default Style configuration with Google-based formatting
// Returns a style configured with 2-space indentation and no column limit
// Uses Google style as base template with conservative alignment settings
//
// NewStyle 创建默认的 Style 配置，基于 Google 格式化样式
// 返回配置了 2 空格缩进和无列限制的样式
// 使用 Google 样式作为基础模板，采用保守的对齐设置
func NewStyle() *Style {
	return &Style{
		BasedOnStyle:                "Google",
		IndentWidth:                 2,
		ColumnLimit:                 0,
		AlignConsecutiveAssignments: false,
	}
}

// DryRun executes clang-format in preview mode without modifying the target file
// Returns the formatted content as output bytes to inspect
// Helps validate formatting changes before applying them
//
// DryRun 在预览模式下执行 clang-format，不修改目标文件
// 返回格式化内容作为输出字节供检查
// 有助于在应用更改之前验证格式化效果
func DryRun(config *osexec.ExecConfig, protoPath string, style *Style) (output []byte, err error) {
	return run(config, []string{protoPath, "-style", neatjsons.Sjson(style)})
}

// Format executes clang-format with in-place modification flag (-i)
// Applies formatting changes to the target file
// Use clang-format --help to see available options and flags
//
// Format 使用就地修改标志 (-i) 执行 clang-format
// 直接对目标文件应用格式化更改
// 使用 clang-format --help 查看可用选项和标志
func Format(config *osexec.ExecConfig, protoPath string, style *Style) (output []byte, err error) {
	return run(config, []string{"-i", protoPath, "-style", neatjsons.Sjson(style)})
}

// run executes the clang-format command with specified arguments
// Requires clang-format to be present and accessible in PATH
// Setup: brew install clang-format (macOS) and such package approaches
// Check: clang-format --version
//
// run 使用指定参数执行 clang-format 命令
// 需要安装 clang-format 并在 PATH 中可访问
// 安装: brew install clang-format (macOS) 和类似的包方法
// 验证: clang-format --version
func run(config *osexec.ExecConfig, args []string) (output []byte, err error) {
	return config.Exec("clang-format", args...)
}

// FormatProject executes clang-format on files with specified extension in a project path
// Walks through the project structure and formats matching source files
// Takes a single extension setting to process one file type at a time
// Returns issues if formatting operation fails within the project
//
// FormatProject 对项目路径中指定扩展名的文件执行 clang-format
// 遍历项目结构并格式化匹配的源文件
// 接受单个扩展名设置，一次处理一种文件类型
// 如果在项目遍历中格式化操作失败则返回问题
func FormatProject(config *osexec.ExecConfig, projectPath string, extension string, style *Style) error {
	// Walk through files matching the extension in project path
	// 遍历项目路径中匹配扩展名的文件
	if err := utils.WalkFiles(projectPath, extension, func(path string, info os.FileInfo) error {
		// Log the file being processed
		// 记录正在处理的文件
		zaplog.LOG.Debug("clang-format", zap.String("path", path))

		// Ensure file exists before formatting
		// 格式化前确保文件存在
		osmustexist.MustFile(path)

		// Format the file in-place
		// 就地格式化文件
		output, err := Format(config, path, style)
		if err != nil {
			return erero.Wro(err)
		}

		// Log output if clang-format returns anything (warnings and such)
		// 如果 clang-format 返回输出则记录（警告等信息）
		if len(output) > 0 {
			zaplog.LOG.Debug("clang-format", zap.String("path", path), zap.ByteString("output", output))
		}
		return nil
	}); err != nil {
		return erero.Wro(err)
	}
	return nil
}
