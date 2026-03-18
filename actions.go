package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

var formatFileInfo = "Path: %s\tName: %s\tName Length: %d\tDate Modified: %s\t\n"

func listFileInfo(path string, out io.Writer, info os.FileInfo) error {
	fname := info.Name()
	lenFname := len(fname)
	_, err := fmt.Fprintf(out, formatFileInfo, path, fname, lenFname, info.ModTime())
	return err
}

func listFile(path string, out io.Writer) error {
	_, err := fmt.Fprintln(out, path)
	return err
}

func archiveFile(destDir, root, path string) error {

	info, err := os.Stat(destDir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", destDir)
	}

	pathRel, err := filepath.Rel(root, filepath.Dir(path))
	if err != nil {
		return err
	}
	dest := fmt.Sprintf("%s.gz", filepath.Base(path))
	targetPath := filepath.Join(destDir, pathRel, dest)

	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(targetPath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return err
	}

	in, err := os.Open(path)
	if err != nil {
		return err
	}
	// 关闭输入文件时的报错不重要，只是读取数据，没有写入数据，可以忽略
	defer in.Close()

	zw := gzip.NewWriter(out)
	zw.Name = filepath.Base(path)
	if _, err := io.Copy(zw, in); err != nil {
		return err
	}
	// 压缩结束后，如果无法正常关闭，则返回错误，不能忽略
	if err := zw.Close(); err != nil {
		return err
	}
	// 关闭输出文件时的报错很重要，如果无法正常关闭，必须返回错误
	return out.Close()
}

func delFile(path string, dryRun bool, logger *log.Logger) error {
	if dryRun {
		logger.Println("[DRY RUN]", path)
		return nil
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	logger.Println(path)
	return nil
}

func filterOut(path string, cfg config, info os.FileInfo) bool {
	// 过滤掉非空文件夹
	if cfg.prune {
		// 如果不是文件夹，则过滤掉
		if !info.IsDir() {
			return true
		}
		// 如果是文件夹，则判断是否为空
		entries, err := os.ReadDir(path)
		if err != nil {
			// 如果无法读取目录，则过滤掉
			return true
		}
		// 保留空文件夹
		if len(entries) == 0 {
			return false
		}
		return true
	}
	// 过滤掉所有的文件夹
	if info.IsDir() {
		return true
	}
	// 过滤掉小于指定大小的文件
	if info.Size() < cfg.size {
		return true
	}
	// 过滤掉修改时间早已指定时间的文件
	if info.ModTime().Before(cfg.modified) {
		// 即使用户没有输入修改时间也没有关系，因为，
		// Time 类型的默认值是 0001-01-01 00:00:00.000000000 +0000 UTC，小于任何实际的时间
		// The zero value of type Time is January 1, year 1, 00:00:00.000000000 UTC.
		return true
	}
	// 过滤掉文件名长度小于等于指定值的文件
	if cfg.nLength > 0 && len(info.Name()) <= cfg.nLength {
		return true
	}
	// 忽略空后缀。用户没有输入后缀，无需按照后缀过滤文件
	if len(cfg.extMap) == 0 {
		return false
	}
	// 过滤掉非指定后缀的文件
	_, present := cfg.extMap[filepath.Ext(path)]
	return !present

	// 过滤掉非指定后缀的文件
	// var shouldFilterOut bool
	// for _, ext := range cfg.exts {
	// 	// 忽略空后缀
	// 	if ext == "" {
	// 		continue
	// 	}
	// 	// 如果后缀匹配，则跳出循环，不再匹配列表中的其他后缀
	// 	if ext == filepath.Ext(path) {
	// 		shouldFilterOut = false
	// 		break
	// 	}
	// 	// 如果后缀不匹配，则继续循环，确认列表中的其他后缀是否匹配
	// 	if ext != filepath.Ext(path) {
	// 		shouldFilterOut = true
	// 	}
	// }
	// return shouldFilterOut
}
