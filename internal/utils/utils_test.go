package utils

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/runpath"
)

// TestWalkFiles verifies file system navigation with extension matching
// Walks through parent path and processes all Go files found
// Logs each matched file path to validate navigation function
//
// TestWalkFiles 验证带扩展名匹配的文件系统导航
// 遍历父路径并处理找到的所有 Go 文件
// 记录每个匹配的文件路径以验证导航功能
func TestWalkFiles(t *testing.T) {
	path := runpath.PARENT.Path()
	require.NoError(t, WalkFiles(path, ".go", func(path string, info os.FileInfo) error {
		t.Log(path)
		return nil
	}))
}
