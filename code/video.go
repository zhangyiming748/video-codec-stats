package code

import (
	"analyze/util"
	"analyze/video"
	"log"
)

func IsNotH265(reportPath, root string)  {
	result := video.AnalyzeVideo(root)
	util.GenerateMarkdownTable(result,reportPath)
	log.Println("Markdown table generated successfully.")
}
