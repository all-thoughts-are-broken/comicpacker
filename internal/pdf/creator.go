package pdf

import (
	"comicpacker/internal/utils"
	"fmt"
	"github.com/jung-kurt/gofpdf"
	"os"
	"path/filepath"
	"time"
)

type ImageItem struct {
	Path          string
	Width, Height float64
}

// GetImageList 获取图片列表
func GetImageList(dir string) ([]string, error) {
	var imageList []string
	var err error

	imageList, err = getImagesFromDirectory(dir)

	if err != nil {
		return nil, err
	}

	return imageList, nil
}

// getImagesFromDirectory 从单层目录获取图片文件
func getImagesFromDirectory(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var images []string
	for _, entry := range entries {
		if !entry.IsDir() {
			filename := entry.Name()
			ext := filepath.Ext(filename)
			if utils.IsImageFile(ext) {
				imagePath := filepath.Join(dir, filename)
				images = append(images, imagePath)
			}
		}
	}

	// 对图片文件进行排序
	utils.SortNumericPaths(images)

	return images, nil
}

func ConvertImagesToPDF(images []string, output, password string) error {
	startTime := time.Now()
	totalImages := len(images)

	// 记录开始处理信息
	utils.LogInfo("开始创建PDF",
		utils.Int("图片数量", totalImages),
		utils.Str("输出文件", output),
		utils.Bool("密码保护", password != ""))

	// 确保输出目录存在
	if dir := filepath.Dir(output); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			utils.LogError("创建输出目录失败",
				utils.Err(err),
				utils.Str("目录", dir))
			return err
		}
	}

	pdf := gofpdf.NewCustom(&gofpdf.InitType{
		UnitStr: "pt", // 使用点(point)作为单位，1pt = 1/72英寸
	})
	// 存放图片信息的切片
	imageItems := make([]ImageItem, 0)
	for _, image := range images {
		// 检查图片是否存在
		if _, err := os.Stat(image); os.IsNotExist(err) {
			utils.LogWarn("图片文件不存在",
				utils.Str("图片路径", image),
				utils.Err(err))
			continue
		}
		// 注册图像获取原始尺寸
		imgInfo := pdf.RegisterImage(image, "")
		if imgInfo == nil {
			utils.LogWarn("图片注册失败 - 跳过",
				utils.Str("图片路径", image),
				utils.Str("可能原因", "无效图片格式或损坏文件"))
			continue
		}
		imageItems = append(imageItems, ImageItem{
			Path:   image,
			Width:  imgInfo.Width(),
			Height: imgInfo.Height(),
		})
	}
	// 计算最终 PDF 大小
	var (
		finalWidth          = imageItems[0].Width // 每张图的w应该是一样的
		finalHeight float64 = 0
	)
	// 累加计算h
	for _, item := range imageItems {
		finalHeight += item.Height
	}
	utils.LogInfo("最终 PDF 大小",
		utils.Float64("width", finalWidth),
		utils.Float64("height", finalHeight),
	)
	// 设置最终尺寸的自定义页面
	pdf.AddPageFormat("", gofpdf.SizeType{
		Wd: finalWidth,
		Ht: finalHeight,
	})
	processedCount := 0
	// 记录图片的y坐标
	var y float64 = 0
	for i, imageItem := range imageItems {
		utils.LogDebug("添加图片",
			utils.Str("图片路径", imageItem.Path),
			utils.Int("当前进度", i+1),
			utils.Int("剩余数量", totalImages-i-1))
		// 添加图片
		pdf.ImageOptions(
			imageItem.Path,
			0,                // x坐标（左上角）
			y,                // y坐标（左上角）
			imageItem.Width,  // 宽度
			imageItem.Height, // 高度
			false,            // 不使用流
			gofpdf.ImageOptions{
				ImageType: "JPEG",
			},
			0,
			"",
		)
		y += imageItem.Height
		processedCount++
	}

	if processedCount == 0 {
		err := fmt.Errorf("没有成功添加任何图片到PDF: 共 %d 张图片全部失败", totalImages)
		utils.LogError("PDF创建失败", utils.Err(err))
		return err
	}

	// 设置基础加密
	if password != "" {
		utils.LogInfo("设置PDF密码保护",
			utils.Int("成功添加图片数", processedCount))
		pdf.SetProtection(gofpdf.CnProtectPrint, password, password)
	}

	// 生成PDF文件
	err := pdf.OutputFileAndClose(output)
	if err != nil {
		utils.LogError("生成PDF文件失败",
			utils.Err(err),
			utils.Str("输出文件", output))
		return err
	}

	// 记录成功结果
	duration := time.Since(startTime)

	// 获取最终PDF文件大小
	fileInfo, _ := os.Stat(output)
	fileSize := ""
	if fileInfo != nil {
		size := fileInfo.Size()
		switch {
		case size > 1024*1024:
			fileSize = fmt.Sprintf("%.2f MB", float64(size)/(1024*1024))
		case size > 1024:
			fileSize = fmt.Sprintf("%.2f KB", float64(size)/1024)
		default:
			fileSize = fmt.Sprintf("%d bytes", size)
		}
	} else {
		fileSize = "未知"
	}

	utils.LogInfo("PDF创建成功",
		utils.Int("总图片数", totalImages),
		utils.Int("成功添加数", processedCount),
		utils.Int("失败数", totalImages-processedCount),
		utils.Str("输出文件", output),
		utils.Str("处理耗时", duration.Round(time.Millisecond).String()),
		utils.Str("文件大小", fileSize),
		utils.Str("处理速度", fmt.Sprintf("%.1f 张/秒", float64(processedCount)/duration.Seconds())))

	return nil
}
