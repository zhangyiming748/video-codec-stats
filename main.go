package main

import (
	"log"
	"os"

	"analyze/code"

	"github.com/spf13/cobra"
)

//使用cobra实现本程序的cli调用功能
//根命令名称 analyze
//子命令名称 video 参数 -d --dir 默认为当前目录 对应函数IsNotH265中的root
//子命令名称 video 参数 -r --report 默认为当前目录下的report.md文件 对应函数IsNotH265中的reportPath

func main() {
	var rootDir string
	var reportPath string

	// 根命令
	var rootCmd = &cobra.Command{
		Use:   "analyze",
		Short: "Analyze tool for media files",
		Long:  "A CLI tool to analyze media files and generate reports",
	}

	// video 子命令
	var videoCmd = &cobra.Command{
		Use:   "video",
		Short: "Analyze video files",
		Long:  "Analyze video files in the specified directory and generate a report",
		Run: func(cmd *cobra.Command, args []string) {
			code.IsNotH265(reportPath, rootDir)
		},
	}

	// 添加参数
	videoCmd.Flags().StringVarP(&rootDir, "dir", "d", ".", "Directory to analyze (default: current directory)")
	videoCmd.Flags().StringVarP(&reportPath, "report", "r", "report.md", "Report output file path (default: report.md)")

	// 将子命令添加到根命令
	rootCmd.AddCommand(videoCmd)

	// 执行命令
	if err := rootCmd.Execute(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}
