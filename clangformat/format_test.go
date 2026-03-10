package clangformat_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yylego/clang-format/clangformat"
	"github.com/stretchr/testify/require"
	"github.com/yylego/must"
	"github.com/yylego/osexec"
	"github.com/yylego/rese"
)

// TestClangFormatDryRun verifies DryRun preview mode without modifying source files
// Creates C++ file with improper formatting and validates formatted output
// Ensures original file remains unchanged when using preview mode
//
// TestClangFormatDryRun 验证 DryRun 预览模式不修改源文件
// 创建格式不规范的 C++ 文件并验证格式化输出
// 确保使用预览模式时原始文件保持不变
func TestClangFormatDryRun(t *testing.T) {
	// Create temp path to test the function
	// 创建临时路径用于测试
	tempDIR := rese.V1(os.MkdirTemp("", "clang-format-test-*"))
	defer func() { must.Done(os.RemoveAll(tempDIR)) }()

	// Create a C++ file with improper formatting (clang-format handles C/C++ code)
	// 创建一个格式不规范的 C++ 文件（clang-format 主要用于 C/C++ 格式化）
	cppFile := filepath.Join(tempDIR, "test.cpp")
	const originalContent = `#include<iostream>
using namespace std;

int main(){
int   x=10;
string name  =  "test";
  cout<<name<<endl;
    return 0;
}`

	must.Done(os.WriteFile(cppFile, []byte(originalContent), 0644))

	// Read and print the source content
	// 读取原始内容并打印
	t.Log("=== 原始文件内容 ===")
	t.Log(originalContent)

	// Execute DryRun to get formatted content
	// 执行 DryRun 获取格式化后的内容
	execConfig := osexec.NewExecConfig().WithDebug()
	style := clangformat.NewStyle()

	output, err := clangformat.DryRun(execConfig, cppFile, style)
	require.NoError(t, err)
	require.NotEmpty(t, output)

	// Print formatted content
	// 打印格式化后的内容
	t.Log("=== 格式化后的内容 ===")
	t.Log(string(output))

	// Print expected outcome to compare
	// 打印预期结果用于对比
	t.Log("=== 预期的格式化结果 ===")
	const expectedResult = `#include <iostream>
using namespace std;

int main() {
  int x = 10;
  string name = "test";
  cout << name << endl;
  return 0;
}
`
	t.Log(expectedResult)

	// Ensure formatting changed the content
	// 验证格式化确实发生了变化
	require.NotEqual(t, strings.TrimSpace(originalContent), strings.TrimSpace(string(output)))

	// Check formatting matches expected outcome (trim whitespace when comparing)
	// 验证格式化结果符合预期（去除首尾空白符进行比较）
	require.Equal(t, strings.TrimSpace(expectedResult), strings.TrimSpace(string(output)))

	// Check that source file content was not modified (DryRun should not change files)
	// 验证原文件内容未被修改（DryRun 不应该修改文件）
	actualContent := rese.V1(os.ReadFile(cppFile))
	require.Equal(t, originalContent, string(actualContent))
}

// TestClangFormatInPlace verifies in-place formatting modifies files as expected
// Creates C++ file with improper formatting and validates in-place modification
// Ensures formatted content matches expected outcome when file is modified
//
// TestClangFormatInPlace 验证就地格式化按预期修改文件
// 创建格式不规范的 C++ 文件并验证就地修改
// 确保文件被修改时格式化内容符合预期结果
func TestClangFormatInPlace(t *testing.T) {
	// Create temp path to test in-place formatting
	// 创建临时路径用于测试
	tempDIR := rese.V1(os.MkdirTemp("", "clang-format-inplace-test-*"))
	defer func() { must.Done(os.RemoveAll(tempDIR)) }()

	// Create C++ file with improper formatting
	// 创建另一个格式不规范的 C++ 文件
	cppFile := filepath.Join(tempDIR, "service.cpp")
	const originalContent = `#include<vector>
#include<string>

class DataService{
public:
void processData(vector<string>&data){
for(auto&item:data){
cout<<item<<endl;
}
}
};`

	must.Done(os.WriteFile(cppFile, []byte(originalContent), 0644))

	// Read and print content before formatting
	// 读取原始内容并打印
	t.Log("=== 格式化前的文件内容 ===")
	t.Log(originalContent)

	// Execute formatting operation
	// 执行格式化操作
	execConfig := osexec.NewExecConfig().WithDebug()
	style := clangformat.NewStyle()

	output, err := clangformat.Format(execConfig, cppFile, style)
	require.NoError(t, err)

	// Format operation doesn't return content (modifies file in-place), so output might be empty
	// Format 操作通常不返回内容（因为直接修改文件），所以 output 可能为空
	t.Log("=== Format 操作输出 ===")
	if len(output) > 0 {
		t.Log(string(output))
	} else {
		t.Log("(Format 操作无输出，已直接修改文件)")
	}

	// Read formatted file content
	// 读取格式化后的文件内容
	formattedContent := rese.V1(os.ReadFile(cppFile))
	t.Log("=== 格式化后的文件内容 ===")
	t.Log(string(formattedContent))

	// Print expected outcome to compare
	// 打印预期结果用于对比
	t.Log("=== 预期的格式化结果 ===")
	const expectedResult = `#include <string>
#include <vector>

class DataService {
 public:
  void processData(vector<string>& data) {
    for (auto& item : data) {
      cout << item << endl;
    }
  }
};
`
	t.Log(expectedResult)

	// Check that file content was modified
	// 验证文件内容确实被修改了
	require.NotEqual(t, strings.TrimSpace(originalContent), strings.TrimSpace(string(formattedContent)))

	// Check formatting matches expected outcome (trim whitespace when comparing)
	// 验证格式化结果符合预期（去除首尾空白符进行比较）
	require.Equal(t, strings.TrimSpace(expectedResult), strings.TrimSpace(string(formattedContent)))
}

// TestStyleConfiguration verifies default style configuration values
// Checks that NewStyle creates proper Google-based style settings
// Validates all default formatting options match expected values
//
// TestStyleConfiguration 验证默认样式配置值
// 检查 NewStyle 创建正确的 Google 样式设置
// 验证所有默认格式化选项符合预期值
func TestStyleConfiguration(t *testing.T) {
	// Test default style creation
	// 测试默认样式创建
	style := clangformat.NewStyle()
	require.NotNil(t, style)
	require.Equal(t, "Google", style.BasedOnStyle)
	require.Equal(t, 2, style.IndentWidth)
	require.Equal(t, 0, style.ColumnLimit)
	require.False(t, style.AlignConsecutiveAssignments)
}

// TestCustomStyleConfiguration verifies custom style configuration functionality
// Creates LLVM-based custom style and validates formatting with custom settings
// Ensures clang-format respects custom configuration options
//
// TestCustomStyleConfiguration 验证自定义样式配置功能
// 创建基于 LLVM 的自定义样式并验证使用自定义设置的格式化
// 确保 clang-format 遵守自定义配置选项
func TestCustomStyleConfiguration(t *testing.T) {
	// Test custom style configuration
	// 测试自定义样式配置
	customStyle := &clangformat.Style{
		BasedOnStyle:                "LLVM",
		IndentWidth:                 4,
		ColumnLimit:                 80,
		AlignConsecutiveAssignments: true,
	}

	// Create temp path and file
	// 创建临时路径和文件
	tempDIR := rese.V1(os.MkdirTemp("", "clang-format-custom-test-*"))
	defer func() { must.Done(os.RemoveAll(tempDIR)) }()

	cppFile := filepath.Join(tempDIR, "custom.cpp")
	const originalContent = `int main(){
int x=1;
int y=2;
return x+y;
}`

	must.Done(os.WriteFile(cppFile, []byte(originalContent), 0644))

	// Execute DryRun using custom style
	// 使用自定义样式执行 DryRun
	execConfig := osexec.NewExecConfig().WithDebug()
	output, err := clangformat.DryRun(execConfig, cppFile, customStyle)
	require.NoError(t, err)
	require.NotEmpty(t, output)

	t.Log("=== 自定义样式格式化结果 ===")
	t.Log(string(output))

	// Check formatting changed the content
	// 验证格式化发生了变化
	require.NotEqual(t, strings.TrimSpace(originalContent), strings.TrimSpace(string(output)))
}
