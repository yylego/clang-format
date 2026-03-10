// Package utils: Utility functions supporting file system operations and navigation
// Provides dedicated file walking capabilities with extension filtering
// Designed when using within the clang-format project ecosystem
// Supports recursive path navigation with custom processing callbacks
//
// utils: 文件系统操作和导航的内部工具函数
// 提供带扩展名过滤的专用文件遍历功能
// 专为 clang-format 项目生态系统内部使用而设计
// 支持带自定义处理回调的递归路径导航
package utils

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/yylego/erero"
)

// WalkFiles traverses the file system and processes files with matching extensions
// Executes the provided callback function on each file that matches the specified extension
// Skips hidden paths, handles issues with care, and validates file info before processing
// Returns issues encountered when running the callback
//
// Navigation Strategy:
// - Uses filepath.Walk when recursive path tree navigation
// - Skips hidden paths (names starting with ".")
// - Filters files based on exact extension match
// - Executes custom callback on each matching file
//
// WalkFiles 遍历文件系统并处理匹配扩展名的文件
// 对每个匹配指定扩展名的文件执行提供的回调函数
// 跳过隐藏路径，优雅地处理问题，处理前验证文件信息
// 返回运行回调时遇到的问题
//
// 导航策略：
// - 使用 filepath.Walk 进行递归路径树导航
// - 自动跳过隐藏路径（以 "." 开头的名称）
// - 基于精确的扩展名匹配过滤文件
// - 对每个匹配的文件执行自定义回调
func WalkFiles(root string, extension string, run func(path string, info os.FileInfo) error) error {
	// Use filepath.Walk in recursive fashion to traverse the path tree
	// 使用 filepath.Walk 递归遍历路径树
	if err := filepath.Walk(root,
		func(path string, info os.FileInfo, err error) error {
			// Stop if walk encountered an issue
			// 如果遍历遇到问题则提前返回
			if err != nil {
				return err
			}

			// Skip if file info is absent (should not happen in common situations)
			// 如果文件信息为 nil 则跳过（正常情况下不应发生）
			if info == nil {
				return nil
			}

			// Handle directories
			// 处理目录
			if info.IsDir() {
				// Skip hidden directories (starting with .)
				// 跳过隐藏目录（以 . 开头）
				if strings.HasPrefix(info.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			} else {
				// Skip hidden files (starting with .)
				// 跳过隐藏文件（以 . 开头）
				if strings.HasPrefix(info.Name(), ".") {
					return nil
				}
			}

			// Process file if extension matches
			// 如果扩展名匹配则处理文件
			if filepath.Ext(path) == extension {
				return run(path, info)
			}
			return nil
		},
	); err != nil {
		return erero.Wro(err)
	}
	return nil
}
