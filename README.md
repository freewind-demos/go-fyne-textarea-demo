## 简介

用 Go 的 GUI 库 [Fyne](https://fyne.io) 写一个最基本的文本输入框：一个占满窗口的多行输入区域，底部跟着一行行数与字符数统计。

## 快速开始

### 环境要求

- Go 1.22 或更高版本
- macOS 需要安装 Xcode Command Line Tools（`xcode-select --install`），因为 Fyne 要链接 OpenGL 与 Cocoa

### 运行

```bash
# 下载依赖并直接运行
go run .

# 或者编译成可执行文件再运行
go build -o textarea-demo . && ./textarea-demo
```

## 注意事项

- Fyne 的控件库里其实没有叫 `TextArea` 的类型，多行文本输入就是 `widget.Entry` 打开 `MultiLine` 标志，通常直接用 `widget.NewMultiLineEntry()` 构造。本 Demo 的窗口标题仍然叫 TextArea，方便对照其他框架的同类控件。
- 多行 Entry 里按 Enter 是换行，提交（触发 `OnSubmitted`）需要 Shift+Enter。这个行为和单行 Entry 的 Enter 提交不同。
- 输入框不设置 `Wrapping` 时默认是截断，超长内容不会折行；本 Demo 设成 `fyne.TextWrapWord` 让它按单词折行。

## 教程

1. Fyne 应用的所有内容都挂在 `fyne.App` 上。`app.New()` 创建应用，`a.NewWindow(title)` 创建窗口，最后 `w.ShowAndRun()` 把窗口显示出来并阻塞在事件循环里。

2. 布局用容器组合，而不是手动算坐标。这里用 `container.NewBorder(top, bottom, left, right, center)`：中间给输入框，底部给状态行，输入框自动撑满剩下的区域。窗口缩放时两侧布局会跟着重算。

3. 输入框的交互靠两个回调：`OnChanged` 在每次内容变化时调用，用来刷新统计；`OnSubmitted` 在用户提交时调用，这里把字符数打到终端。

4. 状态行的统计用 `len([]rune(s))` 而不是 `len(s)`，因为 Go 的字符串是 UTF-8 字节序列，中文一个字占三字节，按字节数算会得到三倍的数字。