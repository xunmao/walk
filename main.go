package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type config struct {
	list     bool
	info     bool
	del      bool
	prune    bool
	archive  string
	dryRun   bool
	size     int64
	exts     []string
	extMap   map[string]int
	modified time.Time
	wLog     io.Writer
	nLength  int
}

func main() {
	root := flag.String("root", ".", "The root of the directory tree to start the search.")
	list := flag.Bool("list", false, "List files found by the tool. When specified, no other actions will be executed.")
	info := flag.Bool("info", false, "Print file information. When specified, no other actions will be executed.")
	del := flag.Bool("del", false, "Delete files found by the tool. When specified, no other actions will be executed.")
	prune := flag.Bool("prune", false, "Prune empty folders. When specified, the tool will list empty folders. Thne you can delete them with the \"-del\" flag.")
	archive := flag.String("archive", "", "Archive files found by the tool to the specified directory.")
	dryRun := flag.Bool("dry-run", false, "Print what would happen without actually deleting files.")
	size := flag.Int64("size", 0, "Minimum file size in bytes. When specified, the tool will only match files whose size is larger than this value.")
	ext := flag.String("ext", "", "File extensions to search. When specified, the tool will only match files with these extensions.")
	logFile := flag.String("log", "", "Log file path. When specified, the tool will log its progress to this file.")
	dateStr := flag.String("date", "", "Minimum file modification date. When specified, the tool will only match files modified after this date. Example: \"2006-01-02 15:04:05+07:00\"")
	nLength := flag.Int("name-len", 0, "Minimum file name length. When specified, the tool will only match files whose name length is larger than this value.")
	out := flag.Bool("out", false, "Save the output to a file named \"list\".")

	flag.Parse()

	var (
		file io.Writer = os.Stdout
		err  error
	)
	if *logFile != "" {
		file, err = os.OpenFile(*logFile, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	exts := []string{}
	if *ext != "" {
		exts = []string{*ext}
		exts = append(exts, flag.Args()...)
	}

	var modified time.Time
	if *dateStr != "" {
		timeStr := strings.Replace(*dateStr, " ", "T", 1)
		modified, err = time.Parse(time.RFC3339, timeStr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	cfg := config{
		list:     *list,
		info:     *info,
		del:      *del,
		prune:    *prune,
		archive:  *archive,
		dryRun:   *dryRun,
		size:     *size,
		exts:     exts,
		wLog:     file,
		modified: modified,
		nLength:  *nLength,
	}

	if !*out {
		if err := run(*root, os.Stdout, cfg); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	outFile, err := os.Create("list")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer outFile.Close()

	if err := run(*root, outFile, cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(root string, out io.Writer, cfg config) error {

	delLogger := log.New(cfg.wLog, "DELETED FILE: ", log.LstdFlags)

	extMap := make(map[string]int)
	for _, ext := range cfg.exts {
		extMap[ext] = 1
	}
	cfg.extMap = extMap

	walker := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if filterOut(path, cfg, info) {
			return nil
		}
		if cfg.list {
			return listFile(path, out)
		}
		if cfg.info {
			return listFileInfo(path, out, info)
		}
		if cfg.archive != "" {
			if err := archiveFile(cfg.archive, root, path); err != nil {
				return err
			}
		}
		if cfg.del {
			return delFile(path, cfg.dryRun, delLogger)
		}

		return listFile(path, out)
	}
	return filepath.Walk(root, walker)
}
