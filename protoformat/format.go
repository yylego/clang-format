// Package protoformat: Dedicated Protocol Buffers formatting engine using Clang-Format
// Provides high-end interface when formatting .proto files with smart project navigation
// Features batch processing capabilities with configurable styling and extensive logging
// Built on top of clangformat package to provide dependable formatting operations
//
// protoformat: 使用 Clang-Format 的专用 Protocol Buffers 格式化引擎
// 为 .proto 文件格式化提供顶级接口，支持智能项目导航
// 具有批处理功能，可配置样式和全面日志记录
// 基于 clangformat 包构建，提供可靠的格式化操作
package protoformat

import (
	"os"

	"github.com/yylego/clang-format/clangformat"
	"github.com/yylego/clang-format/internal/utils"
	"github.com/yylego/erero"
	"github.com/yylego/tint"
	"github.com/yylego/osexec"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// NewStyle creates a Protocol Buffers optimized Style configuration
// Returns a Google-based style tuned when formatting .proto files
// Uses conservative settings that suit most Protocol Buffer projects
//
// Configuration Details:
// - BasedOnStyle: "Google" - Follows Google's Proto style guide
// - IndentWidth: 2 - Proto definitions use two-space indentation
// - ColumnLimit: 0 - No line width limit (proto files can be wide)
// - AlignConsecutiveAssignments: false - Field alignment kept simple
//
// NewStyle 创建针对 Protocol Buffers 优化的样式配置
// 返回专门为 .proto 文件格式化调优的 Google 样式
// 使用适合大多数 Protocol Buffer 项目的保守设置
//
// 配置详情：
// - BasedOnStyle: "Google" - 遵循 Google 的 Proto 风格指南
// - IndentWidth: 2 - Proto 定义使用两空格缩进
// - ColumnLimit: 0 - 无行宽限制（proto 文件可以较宽）
// - AlignConsecutiveAssignments: false - 自然的字段对齐
func NewStyle() *clangformat.Style {
	return &clangformat.Style{
		BasedOnStyle:                "Google",
		IndentWidth:                 2,
		ColumnLimit:                 0,
		AlignConsecutiveAssignments: false,
	}
}

// DryRun performs a preview formatting operation on a Protocol Buffer file
// Returns formatted content without modifying the source file
// Wraps clangformat.DryRun with proto-specific context
//
// DryRun 对 Protocol Buffer 文件执行预览格式化操作
// 返回格式化内容而不修改原始文件
// 在 proto 特定上下文中包装 clangformat.DryRun
func DryRun(config *osexec.ExecConfig, protoPath string, style *clangformat.Style) (output []byte, err error) {
	return clangformat.DryRun(config, protoPath, style)
}

// Format applies formatting changes to a Protocol Buffer file
// Modifies the target .proto file in-place with the specified style
// Wraps clangformat.Format with proto-specific context
//
// Format 对 Protocol Buffer 文件应用格式化更改
// 使用指定样式就地修改目标 .proto 文件
// 在 proto 特定上下文中包装 clangformat.Format
func Format(config *osexec.ExecConfig, protoPath string, style *clangformat.Style) (output []byte, err error) {
	return clangformat.Format(config, protoPath, style)
}

// FormatProject performs batch formatting operation on .proto files in a project
// Discovers and formats Protocol Buffer files within the specified path
// Provides detailed logging and validation with success feedback upon completion
// Uses smart file navigation to handle complex project structures
//
// FormatProject 对项目中的所有 .proto 文件执行批量格式化操作
// 递归发现并格式化指定路径内的所有 Protocol Buffer 文件
// 提供详细日志和验证，完成时给出成功反馈
// 使用智能文件遍历处理复杂的项目结构
func FormatProject(config *osexec.ExecConfig, projectPath string, style *clangformat.Style) error {
	// Walk through .proto files in project path using recursive fashion
	// 递归遍历项目路径中的所有 .proto 文件
	if err := utils.WalkFiles(projectPath, ".proto", func(path string, info os.FileInfo) error {
		// Log the proto file being processed
		// 记录正在处理的 proto 文件
		zaplog.LOG.Debug("proto-format", zap.String("path", path))

		// Ensure proto file exists before formatting
		// 格式化前验证 proto 文件存在
		osmustexist.MustFile(path)

		// Format the proto file in-place
		// 就地格式化 proto 文件
		output, err := Format(config, path, style)
		if err != nil {
			return erero.Wro(err)
		}

		// Log output if clang-format returns anything (warnings and such)
		// 如果 clang-format 返回任何输出则记录（通常是警告或错误）
		if len(output) > 0 {
			zaplog.LOG.Debug("proto-format", zap.String("path", path), zap.ByteString("output", output))
		}
		return nil
	}); err != nil {
		return erero.Wro(err)
	}

	// Show green success message upon completion
	// 完成时显示绿色成功消息
	tint.GREEN.ShowMessage("SUCCESS")
	return nil
}
