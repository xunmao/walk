package main_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

var (
	binName = "walk-test"
)

func TestMain(m *testing.M) {
	fmt.Println("Building tool...")

	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", binName)
	err := cmd.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot build tool %s: %s", binName, err)
	}

	fmt.Println("Running tests...")
	result := m.Run()

	fmt.Println("Cleaning up...")
	os.Remove(binName)
	os.Exit(result)
}

func TestWalkCLI(t *testing.T) {
	testCases := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name: "NoActionNoFilter",
			args: []string{"-root", "testdata"},
			expected: fmt.Sprintf("%s\n%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir.txt"),
				filepath.Join("testdata", "dir2", "script.sh"),
			),
		},
		{
			name: "ActionListNoFilter",
			args: []string{"-root", "testdata", "-list"},
			expected: fmt.Sprintf("%s\n%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir.txt"),
				filepath.Join("testdata", "dir2", "script.sh"),
			),
		},
		{
			name: "FilterSizeMatch",
			args: []string{"-root", "testdata", "-size", "10"},
			expected: fmt.Sprintf("%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir.txt"),
			),
		},
		{
			name:     "FilterSizeNoMatch",
			args:     []string{"-root", "testdata", "-size", "100"},
			expected: "",
		},
		{
			name: "FilterExtensionMatch",
			args: []string{"-root", "testdata", "-ext", ".log"},
			expected: fmt.Sprintf("%s\n",
				filepath.Join("testdata", "dir.log"),
			),
		},
		{
			name:     "FilterExtensionNoMatch",
			args:     []string{"-root", "testdata", "-ext", ".go"},
			expected: "",
		},
		{
			name: "FilterSizeExtensionNoMatch",
			args: []string{"-root", "testdata", "-size", "10", "-ext", ".log"},
			expected: fmt.Sprintf("%s\n",
				filepath.Join("testdata", "dir.log"),
			),
		},
		{
			name: "FilterMultipleExtensionMatch",
			args: []string{"-root", "testdata", "-ext", ".log", ".sh"},
			expected: fmt.Sprintf("%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir2", "script.sh"),
			),
		},
		{
			name:     "FilterMultipleExtensionNoMatch",
			args:     []string{"-root", "testdata", "-ext", ".go", ".gz"},
			expected: "",
		},
		// nLength 单独使用测试
		{
			name: "FilterNameLengthOnlyMatch",
			args: []string{"-root", "testdata", "-name-len", "5"},
			expected: fmt.Sprintf("%s\n%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir.txt"),
				filepath.Join("testdata", "dir2", "script.sh"),
			),
		},
		{
			name: "FilterNameLengthOnlyNoMatch",
			args: []string{"-root", "testdata", "-name-len", "7"},
			expected: fmt.Sprintf("%s\n",
				filepath.Join("testdata", "dir2", "script.sh"),
			),
		},
		// nLength 与 size 结合测试
		{
			name: "FilterNameLengthAndSizeMatch",
			args: []string{"-root", "testdata", "-name-len", "5", "-size", "10"},
			expected: fmt.Sprintf("%s\n%s\n",
				filepath.Join("testdata", "dir.log"),
				filepath.Join("testdata", "dir.txt"),
			),
		},
		// nLength 与 ext 结合测试
		{
			name: "FilterNameLengthAndExtMatch",
			args: []string{"-root", "testdata", "-name-len", "5", "-ext", ".log"},
			expected: fmt.Sprintf("%s\n",
				filepath.Join("testdata", "dir.log"),
			),
		},
		// nLength 与 size 和 ext 结合测试
		{
			name: "FilterNameLengthAndSizeAndExtMatch",
			args: []string{"-root", "testdata", "-name-len", "5", "-size", "10", "-ext", ".log"},
			expected: fmt.Sprintf("%s\n",
				filepath.Join("testdata", "dir.log"),
			),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			path, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			cmdPath := filepath.Join(path, binName)
			cmd := exec.Command(cmdPath, tc.args...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != tc.expected {
				t.Errorf("Expected %q, got %q", tc.expected, string(out))
			}
		})
	}
}
