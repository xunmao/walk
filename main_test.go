package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	testCases := []struct {
		name     string
		root     string
		cfg      config
		expected string
	}{
		{
			name: "NoActionNoFilter",
			root: "testdata",
			cfg:  config{list: false, size: 0, exts: []string{}},
			expected: fmt.Sprintf("%s\n%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir.txt"),
				filepath.Join("testdata", "dir2", "script.sh"),
			),
		},
		{
			name: "ActionListNoFilter",
			root: "testdata",
			cfg:  config{list: true, size: 0, exts: []string{}},
			expected: fmt.Sprintf("%s\n%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir.txt"),
				filepath.Join("testdata", "dir2", "script.sh"),
			),
		},
		{
			name: "FilterSizeMatch",
			root: "testdata",
			cfg:  config{list: false, size: 10, exts: []string{}},
			expected: fmt.Sprintf("%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir.txt"),
			),
		},
		{
			name:     "FilterSizeNoMatch",
			root:     "testdata",
			cfg:      config{list: false, size: 100, exts: []string{}},
			expected: "",
		},
		{
			name: "FilterExtensionMatch",
			root: "testdata",
			cfg:  config{list: false, size: 0, exts: []string{".log"}},
			expected: fmt.Sprintf("%s\n",
				filepath.Join("testdata", "dir.log"),
			),
		},
		{
			name:     "FilterExtensionNoMatch",
			root:     "testdata",
			cfg:      config{list: false, size: 0, exts: []string{".go"}},
			expected: "",
		},
		{
			name: "FilterSizeExtensionMatch",
			root: "testdata",
			cfg:  config{list: false, size: 10, exts: []string{".log"}},
			expected: fmt.Sprintf("%s\n",
				filepath.Join("testdata", "dir.log"),
			),
		},
		{
			name: "FilterMultipleExtensionMatch",
			root: "testdata",
			cfg:  config{list: false, size: 0, exts: []string{".log", ".sh"}},
			expected: fmt.Sprintf("%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir2", "script.sh"),
			),
		},
		{
			name:     "FilterMultipleExtensionNoMatch",
			root:     "testdata",
			cfg:      config{list: false, size: 0, exts: []string{".gz", ".go"}},
			expected: "",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := run(tc.root, &out, tc.cfg); err != nil {
				t.Fatal(err)
			}
			if out.String() != tc.expected {
				t.Errorf("Expected %q, got %q", tc.expected, out.String())
			}
		})
	}
}

func TestRunDelExtension(t *testing.T) {
	testCases := []struct {
		name      string
		cfg       config
		extNoDel  string
		nDelete   int
		nNoDelete int
		expected  string
	}{
		{
			name: "DeleteExtensionMatch",
			cfg: config{
				del:  true,
				exts: []string{".txt"},
			},
			extNoDel:  ".log",
			nDelete:   10,
			nNoDelete: 0,
			expected:  "",
		},
		{
			name: "DeleteExtensionNoMatch",
			cfg: config{
				del:  true,
				exts: []string{".txt"},
			},
			extNoDel:  ".log",
			nDelete:   0,
			nNoDelete: 10,
			expected:  "",
		},
		{
			name: "DeleteExtensionMixed",
			cfg: config{
				del:  true,
				exts: []string{".txt"},
			},
			extNoDel:  ".log",
			nDelete:   5,
			nNoDelete: 5,
			expected:  "",
		},
		{
			name: "DeleteExtensionMixedDryRun",
			cfg: config{
				del:    true,
				dryRun: true,
				exts:   []string{".txt"},
			},
			extNoDel:  ".log",
			nDelete:   5,
			nNoDelete: 5,
			expected:  "",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			dir, cleanup := createTempDir(t, map[string]int{
				tc.cfg.exts[0]: tc.nDelete,
				tc.extNoDel:    tc.nNoDelete,
			})
			defer cleanup()

			var (
				out  bytes.Buffer // 代替 os.Stdout 显示命令行输出
				wLog bytes.Buffer // 代替日志文件显示日志
			)
			tc.cfg.wLog = &wLog
			if err := run(dir, &out, tc.cfg); err != nil {
				t.Fatal(err)
			}

			// 确认剩余的文件
			filesLeft, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			expFiles := tc.nNoDelete
			// 如果是 dry-run 模式，则剩余的文件数应该等于所有文件的数量之和
			if tc.cfg.dryRun {
				expFiles = tc.nNoDelete + tc.nDelete
			}
			if len(filesLeft) != expFiles {
				t.Errorf("Expected %d files left, got %d", expFiles, len(filesLeft))
			}

			// 确认命令行输出
			if out.String() != tc.expected {
				t.Errorf("Expected %q, got %q", out.String(), tc.expected)
			}

			// 确认日志文件输出（确保有正确的行数）
			lines := bytes.Split(wLog.Bytes(), []byte("\n"))
			// 输出日志时带换行符，所以期待行数要加1
			expLineNum := tc.nDelete + 1
			if len(lines) != expLineNum {
				t.Errorf("Expected %d lines, got %d", expLineNum, len(lines))
			}
		})
	}
}

func TestRunArchive(t *testing.T) {
	testCases := []struct {
		name         string
		cfg          config
		extNoArchive string
		nArchive     int
		nNoArchive   int
	}{
		{
			name: "ArchiveExtensionMatch",
			cfg: config{
				exts: []string{".log"},
			},
			extNoArchive: ".txt",
			nArchive:     10,
			nNoArchive:   0,
		},
		{
			name: "ArchiveExtensionNoMatch",
			cfg: config{
				exts: []string{".log"},
			},
			extNoArchive: ".txt",
			nArchive:     0,
			nNoArchive:   10,
		},
		{
			name: "ArchiveExtensionMixed",
			cfg: config{
				exts: []string{".log"},
			},
			extNoArchive: ".txt",
			nArchive:     5,
			nNoArchive:   5,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tempDir, cleanup := createTempDir(t, map[string]int{
				tc.cfg.exts[0]:  tc.nArchive,
				tc.extNoArchive: tc.nNoArchive,
			})
			defer cleanup()

			archiveDir, archiveCleanup := createTempDir(t, nil)
			defer archiveCleanup()

			tc.cfg.archive = archiveDir
			var out bytes.Buffer // 代替 os.Stdout 显示命令行输出

			if err := run(tempDir, &out, tc.cfg); err != nil {
				t.Fatal(err)
			}

			// 确认命令行输出
			pattern := fmt.Sprintf("*%s", tc.cfg.exts)
			pattern = filepath.Join(tempDir, pattern)
			files, err := filepath.Glob(pattern)
			if err != nil {
				t.Fatal(err)
			}
			var expOut string
			for _, file := range files {
				expOut += file + "\n"
			}
			if out.String() != expOut {
				t.Errorf("Expected %q, got %q", expOut, out.String())
			}

			// 确认归档文件的数量
			filesArchived, err := os.ReadDir(archiveDir)
			if err != nil {
				t.Fatal(err)
			}
			if len(filesArchived) != tc.nArchive {
				t.Errorf("Expected %d files archived, got %d", tc.nArchive, len(filesArchived))
			}
		})
	}
}

func createTempDir(t *testing.T, files map[string]int) (string, func()) {
	t.Helper()
	dir, err := os.MkdirTemp("temp", "test")
	if err != nil {
		t.Fatal(err)
	}
	for ext, num := range files {
		for i := 0; i < num; i++ {
			fname := fmt.Sprintf("file-%02d%s", i, ext)
			fpath := filepath.Join(dir, fname)
			if err := os.WriteFile(fpath, []byte("Just a test."), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	cleanup := func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
	}
	return dir, cleanup
}

func TestRunFilterDate(t *testing.T) {
	testCases := []struct {
		name     string
		root     string
		cfg      config
		second   int // 模拟文件修改时间：文件的实际修改时间 + 秒数
		expected string
	}{
		{
			name:     "FilterDateNoMatch",
			root:     "testdata",
			cfg:      config{list: false, size: 0, exts: []string{}},
			second:   1,
			expected: "",
		},
		{
			name:     "FilterDateMixed",
			root:     "testdata",
			cfg:      config{list: false, size: 0, exts: []string{}},
			second:   0,
			expected: fmt.Sprintln(filepath.Join("testdata", "test-date.log")),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fname := filepath.Join("testdata", "test-date.log")
			if err := os.WriteFile(fname, []byte("Just a test."), 0644); err != nil {
				t.Fatal(err)
			}
			defer os.Remove(fname)
			info, err := os.Stat(fname)
			if err != nil {
				t.Fatal(err)
			}
			tc.cfg.modified = info.ModTime().Add(time.Duration(tc.second) * time.Second)

			var out bytes.Buffer
			if err := run(tc.root, &out, tc.cfg); err != nil {
				t.Fatal(err)
			}
			if out.String() != tc.expected {
				t.Errorf("Expected %q, got %q", tc.expected, out.String())
			}
		})
	}
}
