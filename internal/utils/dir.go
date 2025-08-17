package utils

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// IsFlatStructure 判断是否为单层目录结构
func IsFlatStructure(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}

	hasSubdirs := false
	hasImageFiles := false

	for _, entry := range entries {
		if entry.IsDir() {
			hasSubdirs = true
		} else if IsImageFile(filepath.Ext(entry.Name())) {
			hasImageFiles = true
		}
	}

	return hasImageFiles && !hasSubdirs
}

// SortNumericPaths 对路径切片进行数字优先排序
func SortNumericPaths(paths []string) {
	sort.Slice(paths, func(i, j int) bool {
		// 获取文件名（不含路径和扩展名）
		nameI := strings.TrimSuffix(filepath.Base(paths[i]), filepath.Ext(paths[i]))
		nameJ := strings.TrimSuffix(filepath.Base(paths[j]), filepath.Ext(paths[j]))

		// 尝试转换为数字比较
		numI, errI := strconv.Atoi(nameI)
		numJ, errJ := strconv.Atoi(nameJ)

		if errI == nil && errJ == nil {
			return numI < numJ
		}

		// 如果无法转换为数字，按文件名排序
		return nameI < nameJ
	})
}

// SortNumericDirs 对目录名切片进行数字优先排序
func SortNumericDirs(dirs []string) {
	sort.Slice(dirs, func(i, j int) bool {
		numI, errI := strconv.Atoi(dirs[i])
		numJ, errJ := strconv.Atoi(dirs[j])

		// 如果转换失败，按字符串排序
		if errI != nil || errJ != nil {
			return dirs[i] < dirs[j]
		}

		return numI < numJ
	})
}
