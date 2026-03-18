package main

import (
	"fmt"
	"io/ioutil"
	"syscall"
	"time"
	"unsafe"
)

const (
	OFN_READONLY        = 0x00000001
	OFN_OVERWRITEPROMPT = 0x00000002
	OFN_HIDEREADONLY    = 0x00000004
	OFN_NOCHANGEDIR     = 0x00000008
	OFN_SHOWHELP        = 0x00000010
	OFN_ENABLEHOOK      = 0x00000020
	OFN_ENABLETEMPLATE  = 0x00000040
	OFN_ENABLETEMPLATEHANDLE = 0x00000080
	OFN_NOVALIDATE      = 0x00000100
	OFN_ALLOWMULTISELECT = 0x00000200
	OFN_EXTENSIONDIFFERENT = 0x00000400
	OFN_PATHMUSTEXIST   = 0x00000800
	OFN_FILEMUSTEXIST   = 0x00001000
	OFN_CREATEPROMPT    = 0x00002000
	OFN_SHAREAWARE      = 0x00004000
	OFN_NOREADONLYRETURN = 0x00008000
	OFN_NOTESTFILECREATE = 0x00010000
	OFN_NONETWORKBUTTON = 0x00020000
	OFN_NOLONGNAMES     = 0x00040000
	OFN_EXPLORER        = 0x00080000
	OFN_NODEREFERENCELINKS = 0x00100000
	OFN_LONGNAMES       = 0x00200000
	OFN_ENABLEINCLUDENOTIFY = 0x00400000
	OFN_ENABLESIZING    = 0x00800000
	OFN_DONTADDTORECENT = 0x02000000
	OFN_FORCESHOWHIDDEN = 0x10000000
)

type OPENFILENAME struct {
	lStructSize     uint32

hwndOwner       uintptr

hInstance       uintptr
	lpstrFilter     *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter  uint32
	nFilterIndex    uint32
	lpstrFile       *uint16
	nMaxFile        uint32
	lpstrFileTitle  *uint16
	nMaxFileTitle   uint32
	lpstrInitialDir *uint16
	lpstrTitle      *uint16
	Flags           uint32
	nFileOffset     int16
	nFileExtension  int16
	lpstrDefExt     *uint16

lCustData       uintptr
	lpfnHook        uintptr
	lpTemplateName  *uint16
}

var (
	user32      = syscall.NewLazyDLL("user32.dll")
	comdlg32    = syscall.NewLazyDLL("comdlg32.dll")

	getOpenFileName = comdlg32.NewProc("GetOpenFileNameW")
	keybdEvent     = user32.NewProc("keybd_event")
)

func ShowOpenFileDialog() (string, error) {
	// 手动构建过滤器字符串
	filterStr := "Text files (*.txt)" + string(0) + "*.txt" + string(0) + "All files (*.*)" + string(0) + "*.*" + string(0)
	filter := make([]uint16, len(filterStr))
	for i, c := range filterStr {
		filter[i] = uint16(c)
	}
	filePath := make([]uint16, 260)
	fileTitle := make([]uint16, 260)
	title := syscall.StringToUTF16("Select Text File")
	defExt := syscall.StringToUTF16("txt")

	ofn := OPENFILENAME{
		lStructSize:     uint32(unsafe.Sizeof(OPENFILENAME{})),
		hwndOwner:       0,
		hInstance:       0,
		lpstrFilter:     &filter[0],
		lpstrFile:       &filePath[0],
		nMaxFile:        uint32(len(filePath)),
		lpstrFileTitle:  &fileTitle[0],
		nMaxFileTitle:   uint32(len(fileTitle)),
		lpstrInitialDir: nil,
		lpstrTitle:      &title[0],
		Flags:           OFN_PATHMUSTEXIST | OFN_FILEMUSTEXIST | OFN_HIDEREADONLY,
		lpstrDefExt:     &defExt[0],
	}

	r, _, _ := getOpenFileName.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return "", fmt.Errorf("user canceled")
	}

	return syscall.UTF16ToString(filePath), nil
}

func keybdEventWrapper(bVk, bScan, dwFlags, dwExtraInfo uint32) {
	keybdEvent.Call(uintptr(bVk), uintptr(bScan), uintptr(dwFlags), uintptr(dwExtraInfo))
}

func TypeChar(c rune) {
	// 简单的键盘模拟实现
	// 注意：这只是一个基本实现，可能无法处理所有字符
	if c == ' ' {
		// 空格键
		keybdEventWrapper(0x20, 0, 0, 0)
		time.Sleep(10 * time.Millisecond)
		keybdEventWrapper(0x20, 0, 0x0002, 0)
	} else if c == '\n' {
		// 回车键
		keybdEventWrapper(0x0D, 0, 0, 0)
		time.Sleep(10 * time.Millisecond)
		keybdEventWrapper(0x0D, 0, 0x0002, 0)
	} else if c >= 'a' && c <= 'z' {
		// 小写字母
		keybdEventWrapper(uint32(c), 0, 0, 0)
		time.Sleep(10 * time.Millisecond)
		keybdEventWrapper(uint32(c), 0, 0x0002, 0)
	} else if c >= 'A' && c <= 'Z' {
		// 大写字母（需要Shift键）
		keybdEventWrapper(0x10, 0, 0, 0) // Shift键按下
		time.Sleep(10 * time.Millisecond)
		keybdEventWrapper(uint32(c+32), 0, 0, 0) // 按下对应的小写字母键
		time.Sleep(10 * time.Millisecond)
		keybdEventWrapper(uint32(c+32), 0, 0x0002, 0) // 释放字母键
		time.Sleep(10 * time.Millisecond)
		keybdEventWrapper(0x10, 0, 0x0002, 0) // 释放Shift键
	} else {
		// 其他字符（简单处理）
		keybdEventWrapper(uint32(c), 0, 0, 0)
		time.Sleep(10 * time.Millisecond)
		keybdEventWrapper(uint32(c), 0, 0x0002, 0)
	}
}

func main() {
	// 弹出文件选择对话框
	fmt.Println("请选择一个 txt 文件...")
	filePath, err := ShowOpenFileDialog()
	if err != nil {
		fmt.Printf("文件选择失败: %v\n", err)
		return
	}

	// 读取文件内容
	fmt.Printf("读取文件: %s\n", filePath)
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		fmt.Printf("文件读取失败: %v\n", err)
		return
	}

	// 提示用户准备
	fmt.Println("3秒后开始输入，请将光标移动到需要输入的位置...")
	time.Sleep(3 * time.Second)

	// 模拟键盘输入
	fmt.Println("开始输入...")
	text := string(content)
	for _, char := range text {
		TypeChar(char)
		time.Sleep(50 * time.Millisecond) // 模拟真实打字速度
	}

	fmt.Println("输入完成！")
}