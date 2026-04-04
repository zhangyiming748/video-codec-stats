package video

import (
	"log"

	"github.com/zhangyiming748/FastMediaInfo"
	"github.com/zhangyiming748/finder"
)

func AnalyzeVideo(root string) map[string]int {
	folders := finder.FindAllFolders(root)
	m := make(map[string]int, 0)
	for i, folder := range folders {
		log.Printf("开始处理第 %d/%d 个文件夹\n", i+1, len(folders))
		videos := finder.FindAllVideosInRoot(folder)
		positive := 0
		negative := 0
		for j, video := range videos {
			log.Printf("开始处理第 %d/%d 个视频\n", j+1, len(videos))
			// TODO: 处理视频
			mi := FastMediaInfo.GetStandMediaInfo(video)
			videoInfo := mi.Video
			if videoInfo.Format == "HEVC" {
				positive++
			} else {
				negative++
			}
		}
		m[folder] = negative
		log.Printf("文件夹 %s 中,HEVC 视频数量为 %d,非 HEVC 视频数量为 %d\n", folder, positive, negative)
	}
	return m
}
