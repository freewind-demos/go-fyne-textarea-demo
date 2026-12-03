package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	// 创建 Fyne 应用，它负责初始化窗口系统与事件循环
	a := app.New()

	// 创建一个普通窗口，标题显示在系统标题栏上
	w := a.NewWindow("Fyne · 多行文本输入")

	// 设置窗口的初始尺寸，单位是逻辑像素
	w.Resize(fyne.NewSize(640, 460))

	// Fyne 没有名为 TextArea 的控件，多行文本框是 Entry 的多行模式
	entry := widget.NewMultiLineEntry()

	// 按单词换行，长文本自动折行而不是出现横向滚动条
	entry.Wrapping = fyne.TextWrapWord

	// 内容为空时显示的灰色占位提示
	entry.SetPlaceHolder("在这里输入多行文本…")

	// 填入初始文本，让窗口打开后立刻有内容可看
	entry.SetText("Fyne 的多行文本框\n\n这是最基本的 TextArea 示例，直接打字即可编辑。\n按 Shift+Enter 或 Return 触发提交。")

	// 底部状态行，实时显示行数与字符数，用来验证输入确实被接收
	status := widget.NewLabel("")

	// 统计文本的行数与字符数并写回状态行
	update := func(s string) {
		// 行数等于换行符切分后的段数
		lines := len(strings.Split(s, "\n"))
		// 字符数按 rune 统计，一个汉字只算一个字
		status.SetText(fmt.Sprintf("%d 行 · %d 字符", lines, len([]rune(s))))
	}

	// 内容每次变化都重新统计，形成即时反馈
	entry.OnChanged = update

	// 提交时把内容长度打到终端，方便观察回调时机
	entry.OnSubmitted = func(s string) {
		fmt.Printf("submitted: %d chars\n", len([]rune(s)))
	}

	// 初始化时先统计一次初始文本
	update(entry.Text)

	// 输入框占用全部剩余空间，状态行固定在窗口底部
	w.SetContent(container.NewBorder(nil, status, nil, nil, entry))

	// 显示窗口并进入事件循环，窗口关闭后程序退出
	w.ShowAndRun()
}
