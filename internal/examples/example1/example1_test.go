package example1_test

import (
	"os"
	"testing"

	"github.com/yylego/clang-format/internal/utils"
	"github.com/yylego/clang-format/protoformat"
	"github.com/stretchr/testify/require"
	"github.com/yylego/erero"
	"github.com/yylego/osexec"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/runpath"
)

// TestDryRun demonstrates DryRun preview mode on proto files in example protos path
// Walks through proto files and displays formatted output without modifying files
// Validates that DryRun works on actual proto files in the project
//
// TestDryRun 演示在示例 protos 路径中的 proto 文件上使用 DryRun 预览模式
// 遍历 proto 文件并显示格式化输出而不修改文件
// 验证 DryRun 在项目中的实际 proto 文件上工作
func TestDryRun(t *testing.T) {
	projectPath := osmustexist.ROOT(runpath.PARENT.Join("protos"))
	t.Log(projectPath)

	err := utils.WalkFiles(projectPath, ".proto", func(path string, info os.FileInfo) error {
		t.Log(path)
		output, err := protoformat.DryRun(osexec.NewExecConfig().WithDebug(), path, protoformat.NewStyle())
		if err != nil {
			return erero.Wro(err)
		}
		t.Log(string(output))
		return nil
	})
	require.NoError(t, err)
}

// TestFormatProject demonstrates batch formatting on proto files in example protos path
// Formats all proto files in the project path using default Google style
// Validates that FormatProject successfully processes multiple proto files
//
// TestFormatProject 演示在示例 protos 路径中的 proto 文件上进行批量格式化
// 使用默认 Google 样式格式化项目路径中的所有 proto 文件
// 验证 FormatProject 成功处理多个 proto 文件
func TestFormatProject(t *testing.T) {
	projectPath := osmustexist.ROOT(runpath.PARENT.Join("protos"))
	t.Log(projectPath)

	style := protoformat.NewStyle()
	commandConfig := osexec.NewExecConfig().WithDebug()
	err := protoformat.FormatProject(commandConfig, projectPath, style)
	require.NoError(t, err)
}
