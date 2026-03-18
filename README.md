# walk 文件系统遍历工具

这是一个用 Go 语言编写的多功能文件系统遍历工具，可以高效地管理和操作文件系统中的文件。

## 功能

- **文件列出**: 列出符合条件的文件（支持递归遍历子文件夹）
- **文件信息**: 显示文件的详细信息（路径、名称、大小、修改时间等）
- **文件删除**: 删除符合条件的文件
- **文件归档**: 将文件压缩归档到指定目录（自动使用 gzip 压缩）
- **空文件夹修剪**: 删除空的文件夹
- **文件过滤**: 按大小、扩展名、修改时间、文件名长度等条件过滤文件
- **日志记录**: 将操作记录到日志文件
- **模拟运行**: 预览操作结果而不实际执行
- **多扩展名支持**: 同时支持多个文件扩展名过滤

## 用法

```bash
walk [options]
```

### 命令行选项

| 选项           | 描述                                                           |
| -------------- | -------------------------------------------------------------- |
| `-h`, `--help` | 显示帮助信息                                                   |
| `-root`        | 搜索的根目录（默认：当前目录）                                 |
| `-list`        | 列出找到的文件，不执行其他操作                                 |
| `-info`        | 打印文件信息，不执行其他操作                                   |
| `-del`         | 删除找到的文件，不执行其他操作                                 |
| `-prune`       | 列出空文件夹，以便使用 "-del" 参数删除                         |
| `-archive`     | 将文件归档到指定目录（自动使用 gzip 压缩）                     |
| `-dry-run`     | 模拟运行，不实际删除文件                                       |
| `-size`        | 最小文件大小（字节）                                           |
| `-ext`         | 文件扩展名过滤（可通过命令行参数添加多个扩展名）               |
| `-log`         | 日志文件路径                                                   |
| `-date`        | 最小文件修改日期（RFC3339格式，如：2006-01-02T15:04:05+07:00） |
| `-name-len`    | 最小文件名长度（当指定时，只匹配文件名长度大于此值的文件）     |

## 示例

### 列出所有.log文件
```bash
walk -ext .log -list
```
输出：
```
temp/testdir/logs/log1.log
temp/testdir/logs/log2.log
temp/testdir/logs/log3.log
testdata/dir.log
```

### 显示所有.txt文件的信息
```bash
walk -ext .txt -info
```
输出：
```
Path: temp/testdir/file1.txt    Name: file1.txt Name Length: 9  Date Modified: 2025-08-29 13:28:24 +0800 CST
Path: temp/testdir/text/text1.txt       Name: text1.txt Name Length: 9  Date Modified: 2025-08-29 13:28:24 +0800 CST
Path: temp/testdir/text/text2.txt       Name: text2.txt Name Length: 9  Date Modified: 2025-08-29 13:28:24 +0800 CST
Path: temp/testdir/text/text3.txt       Name: text3.txt Name Length: 9  Date Modified: 2025-08-29 13:28:24 +0800 CST
Path: testdata/dir.txt  Name: dir.txt   Name Length: 7  Date Modified: 2025-08-29 13:28:24 +0800 CST
Path: testdata/testfile.txt     Name: testfile.txt      Name Length: 12 Date Modified: 2026-02-08 21:22:41.196298135 +0800 CST
```

### 显示大于1MB的.txt文件信息
```bash
walk -ext .txt -size 1048576 -info
```
输出：
```
Path: testdata/testfile.txt     Name: testfile.txt      Name Length: 12 Date Modified: 2026-02-08 21:22:41.196298135 +0800 CST
```

### 列出3小时内修改过的文件
```bash
walk -root temp -date "$(date -d "3 hour ago" --rfc-3339=seconds)"
# `date -d "3 hour ago" --rfc-3339=seconds` 的输出格式为：`2025-12-15 18:26:11+08:00`
```
输出：
```
temp/largefile.txt
temp/testdir/file1.txt
temp/testdir/logs/log1.log
temp/testdir/logs/log2.log
temp/testdir/logs/log3.log
temp/testdir/text/text1.txt
temp/testdir/text/text2.txt
temp/testdir/text/text3.txt
```

### 归档testdata文件夹的所有文件到archive目录
```bash
walk -root ./testdata -archive ./archive
```
输出：
```
testdata/dir.log
testdata/dir.txt
testdata/dir2/script.sh
testdata/testfile.txt
```
`archive` 目录下会生成以下文件：
```
$ ls -lh ./archive/
total 16K
-rw-r--r-- 1 thundersoft thundersoft   45 Feb  8 21:27 dir.log.gz
-rw-r--r-- 1 thundersoft thundersoft   54 Feb  8 21:27 dir.txt.gz
drwxr-xr-x 2 thundersoft thundersoft 4.0K Feb  8 21:27 dir2
-rw-r--r-- 1 thundersoft thundersoft 2.1K Feb  8 21:27 testfile.txt.gz
```

### 列出同时包含.log和.txt扩展名的文件
```bash
walk -ext .log .txt -list
```
输出：
```
temp/testdir/logs/log2.log
temp/testdir/logs/log3.log
temp/testdir/text/text1.txt
temp/testdir/text/text2.txt
temp/testdir/text/text3.txt
testdata/dir.log
testdata/dir.txt
testdata/testfile.txt
```

### 列出文件名长度大于5的.txt文件
```bash
walk -ext .txt -name-len 5 -list
```
输出：
```
temp/testdir/file1.txt
temp/testdir/text/text1.txt
temp/testdir/text/text2.txt
temp/testdir/text/text3.txt
testdata/dir.txt
testdata/testfile.txt
```

## 项目结构

```
.
├── main.go             # 主程序入口
├── actions.go          # 核心功能实现
├── main_test.go        # 主程序测试
├── actions_test.go     # 功能测试
├── integration_test.go # 集成测试
├── gen_testdata.sh     # 测试数据生成脚本
├── go.mod              # Go 模块定义文件
├── testdata/           # 测试数据
├── temp/               # 临时文件
├── archive/            # 归档文件示例
├── LEARNING.md         # 学习笔记文件
└── README.md           # 项目说明文档
```

## 测试

### 运行测试

```bash
# 运行所有测试
go test -v ./...

# 生成测试数据（如果需要）
chmod +x gen_testdata.sh
./gen_testdata.sh
```
