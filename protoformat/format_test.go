package protoformat_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yylego/clang-format/protoformat"
	"github.com/stretchr/testify/require"
	"github.com/yylego/must"
	"github.com/yylego/osexec"
	"github.com/yylego/rese"
)

// TestProtoFormatDryRun verifies DryRun preview mode on Protocol Buffer files
// Creates proto file with improper formatting and validates formatted output
// Ensures original proto file remains unchanged when using preview mode
//
// TestProtoFormatDryRun 验证 Protocol Buffer 文件的 DryRun 预览模式
// 创建格式不规范的 proto 文件并验证格式化输出
// 确保使用预览模式时原始 proto 文件保持不变
func TestProtoFormatDryRun(t *testing.T) {
	// Create temp path to test the function
	// 创建临时路径用于测试
	tempDIR := rese.V1(os.MkdirTemp("", "proto-format-test-*"))
	defer func() { must.Done(os.RemoveAll(tempDIR)) }()

	// Create proto file with improper formatting
	// 创建一个格式不规范的 proto 文件
	protoFile := filepath.Join(tempDIR, "test.proto")
	const originalContent = `syntax = "proto3";

package test;

option go_package = "test/proto;test";

message User{
int32    id=1;
string name  =  2;
  string email=3;
}

enum Status{
UNKNOWN=0;
  ACTIVE = 1;
    INACTIVE=2;
}`

	must.Done(os.WriteFile(protoFile, []byte(originalContent), 0644))

	// Read and print the source content
	// 读取原始内容并打印
	t.Log("=== 原始文件内容 ===")
	t.Log(originalContent)

	// Execute DryRun to get formatted content
	// 执行 DryRun 获取格式化后的内容
	execConfig := osexec.NewExecConfig().WithDebug()
	style := protoformat.NewStyle()

	output, err := protoformat.DryRun(execConfig, protoFile, style)
	require.NoError(t, err)
	require.NotEmpty(t, output)

	// Print formatted content
	// 打印格式化后的内容
	t.Log("=== 格式化后的内容 ===")
	t.Log(string(output))

	// Print expected outcome to compare
	// 打印预期结果用于对比
	t.Log("=== 预期的格式化结果 ===")
	const expectedResult = `syntax = "proto3";

package test;

option go_package = "test/proto;test";

message User {
  int32 id = 1;
  string name = 2;
  string email = 3;
}

enum Status {
  UNKNOWN = 0;
  ACTIVE = 1;
  INACTIVE = 2;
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
	actualContent := rese.V1(os.ReadFile(protoFile))
	require.Equal(t, originalContent, string(actualContent))
}

// TestProtoFormatInPlace verifies in-place formatting on Protocol Buffer files
// Creates proto file with improper formatting and validates in-place modification
// Ensures formatted proto content matches expected outcome when file is modified
//
// TestProtoFormatInPlace 验证 Protocol Buffer 文件的就地格式化
// 创建格式不规范的 proto 文件并验证就地修改
// 确保文件被修改时格式化的 proto 内容符合预期结果
func TestProtoFormatInPlace(t *testing.T) {
	// Create temp path to test in-place formatting
	// 创建临时路径用于测试
	tempDIR := rese.V1(os.MkdirTemp("", "proto-format-inplace-test-*"))
	defer func() { must.Done(os.RemoveAll(tempDIR)) }()

	// Create proto file with improper formatting
	// 创建另一个格式不规范的 proto 文件
	protoFile := filepath.Join(tempDIR, "service.proto")
	const originalContent = `syntax="proto3";

package service;

option go_package="service/proto;service";

message Request {
int32 page=1;
int32 size=2;
repeated string filters  =3;
}

message Response{
repeated string data=1;
  int32 total_count   = 2;
}

service TestService {
rpc GetData(Request)returns(Response);
}`

	must.Done(os.WriteFile(protoFile, []byte(originalContent), 0644))

	// Read and print content before formatting
	// 读取原始内容并打印
	t.Log("=== 格式化前的文件内容 ===")
	t.Log(originalContent)

	// Execute formatting operation
	// 执行格式化操作
	execConfig := osexec.NewExecConfig().WithDebug()
	style := protoformat.NewStyle()

	output, err := protoformat.Format(execConfig, protoFile, style)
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
	formattedContent := rese.V1(os.ReadFile(protoFile))
	t.Log("=== 格式化后的文件内容 ===")
	t.Log(string(formattedContent))

	// Print expected outcome to compare
	// 打印预期结果用于对比
	t.Log("=== 预期的格式化结果 ===")
	const expectedResult = `syntax = "proto3";

package service;

option go_package = "service/proto;service";

message Request {
  int32 page = 1;
  int32 size = 2;
  repeated string filters = 3;
}

message Response {
  repeated string data = 1;
  int32 total_count = 2;
}

service TestService {
  rpc GetData(Request) returns (Response);
}
`
	t.Log(expectedResult)

	// Check that file content was modified
	// 验证文件内容确实被修改了
	require.NotEqual(t, strings.TrimSpace(originalContent), strings.TrimSpace(string(formattedContent)))

	// Check formatting matches expected outcome (trim whitespace when comparing)
	// 验证格式化结果符合预期（去除首尾空白符进行比较）
	require.Equal(t, strings.TrimSpace(expectedResult), strings.TrimSpace(string(formattedContent)))
}
