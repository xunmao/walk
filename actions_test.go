package main

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestFilterOut(t *testing.T) {
	testCases := []struct {
		name     string
		file     string
		extMap   map[string]int
		minSize  int64
		second   int // 模拟文件修改时间：文件的实际修改时间 + 秒数
		nLength  int // 文件名最小长度
		expected bool
	}{
		{name: "Directory", file: "testdata/dir2", extMap: make(map[string]int), minSize: 0, expected: true},
		{name: "NoFilter", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, expected: false},
		{name: "FilterSizeMatch", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 10, expected: false},
		{name: "FilterSizeNoMatch", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 100, expected: true},
		{name: "FilterExtensionMatch", file: "testdata/dir.log", extMap: map[string]int{".log": 1}, minSize: 0, expected: false},
		{name: "FilterExtensionNoMatch", file: "testdata/dir.log", extMap: map[string]int{".sh": 1}, minSize: 0, expected: true},
		{name: "FilterDateMatch", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, second: 0, expected: false},
		{name: "FilterDateNoMatch", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, second: 1, expected: true},
		// nLength 正常输入测试用例
		{name: "FilterNameLengthZero", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: 0, expected: false},
		{name: "FilterNameLengthLessThan", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: 5, expected: false},
		{name: "FilterNameLengthEqual", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: 7, expected: true},
		{name: "FilterNameLengthGreaterThan", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: 10, expected: true},
		{name: "FilterNameLengthMatchLonger", file: "testdata/dir2/script.sh", extMap: make(map[string]int), minSize: 0, nLength: 7, expected: false},
		// nLength 边界值测试用例
		{name: "FilterNameLengthBoundaryBelow", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: 6, expected: false},              // 比文件名长度小1
		{name: "FilterNameLengthBoundaryEqual", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: 7, expected: true},               // 等于文件名长度
		{name: "FilterNameLengthBoundaryAbove", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: 8, expected: true},               // 比文件名长度大1
		{name: "FilterNameLengthVeryLarge", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: 1000, expected: true},                // 非常大的值
		{name: "FilterNameLengthBoundaryScriptBelow", file: "testdata/dir2/script.sh", extMap: make(map[string]int), minSize: 0, nLength: 8, expected: false}, // script.sh长度为9，比长度小1
		{name: "FilterNameLengthBoundaryScriptEqual", file: "testdata/dir2/script.sh", extMap: make(map[string]int), minSize: 0, nLength: 9, expected: true},  // script.sh长度为9，等于长度
		// nLength 异常输入测试用例
		{name: "FilterNameLengthNegative", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: -1, expected: false},        // 负值不应该过滤
		{name: "FilterNameLengthNegativeLarge", file: "testdata/dir.log", extMap: make(map[string]int), minSize: 0, nLength: -100, expected: false}, // 较大的负值也不应该过滤
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			info, err := os.Stat(tc.file)
			if err != nil {
				t.Fatal(err)
			}
			modified := info.ModTime().Add(time.Second * time.Duration(tc.second))
			cfg := config{
				extMap:   tc.extMap,
				size:     tc.minSize,
				modified: modified,
				nLength:  tc.nLength,
			}
			res := filterOut(tc.file, cfg, info)
			if res != tc.expected {
				t.Errorf("Expected %t, got %t\n", tc.expected, res)
			}
		})
	}
}

func TestListFile(t *testing.T) {
	var (
		path = "testdata/dir.log"
		out  bytes.Buffer
	)
	if err := listFile(path, &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != path+"\n" {
		t.Errorf("Expected %q, got %q\n", path, out.String())
	}
}
