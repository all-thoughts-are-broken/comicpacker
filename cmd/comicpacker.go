package main

import (
	"comicpacker/internal/config"
	"comicpacker/internal/pdf"
	"comicpacker/internal/utils"
)

func main() {
	// 一些初始化
	utils.InitLogger()
	defer utils.SyncLogger()
	// 解析命令行参数
	args := config.ParseCommandLine()
	// 处理路径
	config.ProcessPaths(&args)
	// 获取图片列表
	imageList, err := pdf.GetImageList(args.Input)
	if err != nil {
		utils.LogError("获取图片失败", utils.Err(err))
	}
	if len(imageList) == 0 {
		utils.LogError("未找到任何图片文件")
	}
	// 创建PDF
	err = pdf.ConvertImagesToPDF(imageList, args.Output, args.Password)
	if err != nil {
		utils.LogError("创建PDF失败", utils.Err(err))
	}
}
