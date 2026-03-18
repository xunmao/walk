# 学习笔记

## 1. 集成测试

由于 main 函数中出现 bug，因此，考虑增加集成测试。

### Bug 内容

修改前的代码：
```go
exts := []string{*ext}
exts = append(exts, flag.Args()...)
```
上述代码会导致，即使不输入 -ext 参数，exts 列表也不为空，而是包含一个空字符串。  
注意：*ext 是一个空字符串。

修改后的代码：
```go
exts := []string{}
if *ext != "" {
	exts = []string{*ext}
	exts = append(exts, flag.Args()...)
}
```
这样可以确保不输入 -ext 参数时，exts 列表为空。

## 2. Exercises 中的题目

### 2.1 Update the walk tool so that it allows the user to provide more than one file extension.

我觉得有两种方法：

#### 2.1.1 将 config.ext 的类型改为 []string

**优点：** 最容易想到  
**缺点：** 在更新 filterOut 函数时，需要遍历列表中的所有后缀，并判断是否匹配。逻辑较复杂，容易出错。

```go
func filterOut(path string, cfg config, info os.FileInfo) bool {
    ......
	var shouldFilterOut bool
	for _, ext := range cfg.exts {
		// 忽略空后缀
		if ext == "" {
			continue
		}
		// 如果后缀匹配，则跳出循环，不再匹配列表中的其他后缀
		if ext == filepath.Ext(path) {
			shouldFilterOut = false
			break
		}
		// 如果后缀不匹配，则继续循环，确认列表中的其他后缀是否匹配
		if ext != filepath.Ext(path) {
			shouldFilterOut = true
		}
	}
    ......
}
```

#### 2.1.2 config.ext 的类型改为 map[string]int

**优点：** `filterOut` 函数更加简洁  
**缺点：** 不容易想到

```go
func filterOut(path string, cfg config, info os.FileInfo) bool {
    ......
	// 忽略空后缀。用户没有输入后缀，无需按照后缀过滤文件
	if len(cfg.extMap) == 0 {
		return false
	}
	// 过滤掉非指定后缀的文件
	_, present := cfg.extMap[filepath.Ext(path)]
	if !present {
		return true
	}
    ......
}
```

## 3. 误删教训

执行了以下命令后，导致所有文件被删除：
```bash
walk.exe -del .txt
```

我原以为只会删除以 .txt 结尾的文件，但结果是所有文件都被删除了。

改善措施：
1. 使用 `-del` 之前，先用 `-dry-run` 确认删除范围
   1. 如果没有开发 `-dry-run` 功能，则优先开发该功能

## 4. 关于命令行工具

使用 unzip 命令解压当前目录下所有 ZIP 文件（注意用引号包裹通配符）：
```bash
unzip "*.zip"
```

关于 unzip 命令的用法，与 Deepseek 的对话如下：  
https://chat.deepseek.com/share/9na1c6qxt2k0urjie7

## 5. TODO

1. 文档：
   1.1 LEARNING
   1.2 README
1. Rules
1. 代码：
   1.1 自动化测试
   1.2 解压缩功能
