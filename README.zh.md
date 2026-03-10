[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/clang-format/release.yml?branch=main&label=BUILD)](https://github.com/yylego/clang-format/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/clang-format)](https://pkg.go.dev/github.com/yylego/clang-format)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/clang-format/main.svg)](https://coveralls.io/github/yylego/clang-format?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.24--1.25-lightgrey.svg)](https://github.com/yylego/clang-format)
[![GitHub Release](https://img.shields.io/github/release/yylego/clang-format.svg)](https://github.com/yylego/clang-format/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/clang-format)](https://goreportcard.com/report/github.com/yylego/clang-format)

# clang-format

clang-format 的 Go 封装工具，支持 Protocol Buffers 和 C/C++ 批量格式化功能。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->
## 英文文档

[ENGLISH README](README.md)
<!-- TEMPLATE (ZH) END: LANGUAGE NAVIGATION -->

## 核心特性

🎯 **智能 Proto 格式化**: 智能的 clang-format 包，默认使用 Google 样式  
⚡ **两种操作模式**: 支持预览（DryRun）和就地格式化两种模式  
🔄 **批量处理**: 递归的项目级 .proto 文件格式化  
🌍 **可配置样式**: 支持 JSON 配置的自定义格式化样式  
📋 **全面日志**: 详细的操作日志和结构化输出

## 安装

### 获取包

```bash
go get github.com/yylego/clang-format@latest
```

### 获取 CLI 命令

```bash
go install github.com/yylego/clang-format/cmd/clang-format-batch@latest
```

## 前置要求

需要先配置 clang-format：

```bash
# macOS
brew install clang-format

# Ubuntu/Debian
sudo apt-get install clang-format

# 验证安装
clang-format --version
```

## 快速开始

### 命令行使用

`clang-format-batch` 命令用于在 Git 项目中格式化文件。使用要求：
- 必须在 Git 仓库中运行
- 必须通过 `--extensions` 标志指定有效的文件扩展名

**基本示例：**

```bash
# 格式化当前项目中的所有 .proto 文件
clang-format-batch --extensions=".proto"

# 格式化 C/C++ 文件
clang-format-batch --extensions=".c,.cpp,.h"

# 格式化多种文件类型
clang-format-batch --extensions=".proto,.c,.cpp,.h"

# 使用短标志
clang-format-batch -e ".proto,.cc,.hh"
```

**支持的文件扩展名：**
- `.proto` - Protocol Buffer 文件
- `.c`, `.cpp`, `.cxx`, `.cc` - C/C++ 源文件
- `.h`, `.hpp`, `.hxx` - C/C++ 头文件

**重要说明：**
- 命令必须在 Git 仓库中运行
- 命令会递归格式化项目中所有匹配的文件
- 自动跳过隐藏文件和目录（以 `.` 开头）
- 原文件会被直接修改（请使用版本控制！）


## 库使用方法

### Protocol Buffers 格式化（主要功能）

`protoformat` 包提供了用于格式化 Protocol Buffer 文件的高级 API：

```go
package main

import (
    "fmt"
    "github.com/yylego/clang-format/protoformat"
    "github.com/yylego/must"
    "github.com/yylego/osexec"
    "github.com/yylego/rese"
)

func main() {
    // 创建执行配置
    execConfig := osexec.NewExecConfig()

    // 创建默认 Proto 样式（基于 Google，2 空格缩进）
    style := protoformat.NewStyle()

    // 预览 .proto 文件格式化（DryRun）
    // 返回格式化内容但不修改文件
    output := rese.V1(protoformat.DryRun(execConfig, "example.proto", style))
    fmt.Println(string(output))

    // 就地格式化单个 .proto 文件
    // 直接修改文件内容
    output = rese.V1(protoformat.Format(execConfig, "example.proto", style))

    // 格式化整个项目（批量处理）
    // 递归格式化目录中的所有 .proto 文件
    must.Done(protoformat.FormatProject(execConfig, "./proto-project", style))
}
```

**关键要点：**
- `DryRun()` - 预览更改而不修改文件（安全使用）
- `Format()` - 对单个文件应用更改（就地修改文件）
- `FormatProject()` - 批量处理目录中的所有 .proto 文件
- 默认使用 Google Proto 样式（2 空格缩进，无列限制）


### 自定义样式配置

您可以自定义格式化样式以匹配项目的编码标准：

```go
// 创建基于 LLVM 约定的自定义样式
customStyle := &clangformat.Style{
    BasedOnStyle:                "LLVM",        // 基础样式模板
    IndentWidth:                 4,             // 每级缩进 4 个空格
    ColumnLimit:                 80,            // 最大行长度
    AlignConsecutiveAssignments: true,         // 垂直对齐等号
}

// 使用自定义样式进行格式化
output := rese.V1(protoformat.DryRun(execConfig, "example.proto", customStyle))
```

**可用的基础样式：**
- `"Google"` - Google C++ 样式指南（默认）
- `"LLVM"` - LLVM 编码标准
- `"Chromium"` - Chromium 项目样式
- `"Mozilla"` - Mozilla 样式指南
- `"WebKit"` - WebKit 样式指南

**常用样式选项：**
- `IndentWidth` - 缩进空格数（通常为 2 或 4）
- `ColumnLimit` - 最大行长度（0 = 无限制）
- `AlignConsecutiveAssignments` - 垂直对齐赋值运算符


### 通用文件格式化（C/C++ 支持）

`clangformat` 包提供了用于格式化任何 clang-format 支持文件的底层 API：

```go
import "github.com/yylego/clang-format/clangformat"

// 创建执行配置和样式
execConfig := osexec.NewExecConfig()
style := clangformat.NewStyle()

// 预览 C++ 文件格式化
output := rese.V1(clangformat.DryRun(execConfig, "example.cpp", style))

// 就地格式化 C++ 文件
output = rese.V1(clangformat.Format(execConfig, "example.cpp", style))

// 批量格式化项目中的所有 .cpp 文件
must.Done(clangformat.FormatProject(execConfig, "./src", ".cpp", style))
```

**注意：** 与 `protoformat.FormatProject()` 不同，`clangformat.FormatProject()` 需要
指定单个文件扩展名。要格式化多种类型，需要多次调用：

```go
// 同时格式化 .cpp 和 .h 文件
must.Done(clangformat.FormatProject(execConfig, "./src", ".cpp", style))
must.Done(clangformat.FormatProject(execConfig, "./src", ".h", style))
```


## API 参考

### clangformat 包

**核心函数：**

- `NewStyle() *Style`
  - 创建默认的基于 Google 的样式配置
  - 返回 2 空格缩进、无列限制的样式
  - 返回的结构体可安全修改以进行自定义

- `DryRun(config *osexec.ExecConfig, path string, style *Style) ([]byte, error)`
  - 预览格式化而不修改文件
  - 返回格式化后的内容字节切片
  - 原文件保持不变
  - 在提交前验证更改时使用

- `Format(config *osexec.ExecConfig, path string, style *Style) ([]byte, error)`
  - 就地对文件应用格式化更改
  - 直接在磁盘上修改文件
  - 成功时返回空字节切片（clang-format 行为）
  - **警告：** 原文件会被覆盖

- `FormatProject(config *osexec.ExecConfig, projectPath string, extension string, style *Style) error`
  - 批量格式化项目中指定扩展名的所有文件
  - 递归遍历目录树
  - 跳过隐藏文件和目录（以 `.` 开头）
  - 一次处理一种扩展名

### protoformat 包

**核心函数：**

- `NewStyle() *clangformat.Style`
  - 创建针对 Protocol Buffers 优化的样式配置
  - 与 `clangformat.NewStyle()` 相同，但提供 Proto 特定上下文
  - 返回专门用于 .proto 文件格式化的 Google 样式

- `DryRun(config *osexec.ExecConfig, protoPath string, style *clangformat.Style) ([]byte, error)`
  - 预览 .proto 文件格式化而不修改
  - 在 proto 特定上下文中包装 `clangformat.DryRun()`
  - 返回格式化后的 Proto 内容

- `Format(config *osexec.ExecConfig, protoPath string, style *clangformat.Style) ([]byte, error)`
  - 就地对单个 .proto 文件应用格式化更改
  - 在 proto 特定上下文中包装 `clangformat.Format()`
  - 直接修改文件

- `FormatProject(config *osexec.ExecConfig, projectPath string, style *clangformat.Style) error`
  - 批量格式化项目中的所有 .proto 文件
  - 自动针对 `.proto` 扩展名
  - 完成时显示绿色成功消息
  - 提供处理每个文件的详细日志


### 样式配置

```go
type Style struct {
    BasedOnStyle                string // "Google", "LLVM", "Chromium" 等
    IndentWidth                 int    // 缩进空格数
    ColumnLimit                 int    // 最大行长度 (0 = 无限制)
    AlignConsecutiveAssignments bool   // 在等号处对齐赋值
}
```

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-09-26 07:39:27.188023 +0000 UTC -->

## 📄 许可证类型

MIT 许可证。详见 [LICENSE](LICENSE)。

---

## 🤝 项目贡献

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **发现问题？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **功能建议？** 创建 issue 讨论您的想法
- 📖 **文档疑惑？** 报告问题，帮助我们改进文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，帮助我们优化性能
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改并编写全面的测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：更新面向用户的文档和提交消息
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）确保向后兼容的代码
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

欢迎通过提交 Merge Request 和报告问题参与项目贡献。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) END: STANDARD PROJECT FOOTER -->

---

## GitHub 标星点赞

[![Stargazers](https://starchart.cc/yylego/clang-format.svg?variant=adaptive)](https://starchart.cc/yylego/clang-format)