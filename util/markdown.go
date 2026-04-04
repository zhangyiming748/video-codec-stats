package util

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func GenerateMarkdownTable(data map[string]int, outputPath string) error {
	// 表头为 |文件夹路径|非HEVC视频数量|
	// 内容为 |data的key|data的value|
	// 在生成表格前先对数据排序 保证按照value从大到小生成最终的表格

	// 将 map 转换为切片以便排序
	type item struct {
		key   string
		value int
	}

	var items []item
	for k, v := range data {
		items = append(items, item{key: k, value: v})
	}

	// 按 value 从大到小排序
	sort.Slice(items, func(i, j int) bool {
		return items[i].value > items[j].value
	})

	// 构建 Markdown 表格
	var sb strings.Builder

	// 添加表头
	sb.WriteString("|文件夹路径|非HEVC视频数量|\n")
	sb.WriteString("|---|---|\n")

	// 添加数据行
	for _, item := range items {
		sb.WriteString(fmt.Sprintf("|%s|%d|\n", item.key, item.value))
	}

	// 使用 os.OpenFile 创建并写入文件
	file, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	_, err = file.WriteString(sb.String())
	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}
