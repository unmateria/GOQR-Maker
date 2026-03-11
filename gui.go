package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

// Win32 API
var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")

	pRegisterClassEx    = user32.NewProc("RegisterClassExW")
	pCreateWindowEx     = user32.NewProc("CreateWindowExW")
	pDefWindowProc      = user32.NewProc("DefWindowProcW")
	pGetMessage         = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessage    = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pShowWindow         = user32.NewProc("ShowWindow")
	pUpdateWindow       = user32.NewProc("UpdateWindow")
	pSendMessage        = user32.NewProc("SendMessageW")
	pGetWindowText      = user32.NewProc("GetWindowTextW")
	pGetWindowTextLen   = user32.NewProc("GetWindowTextLengthW")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pGetModuleHandle    = kernel32.NewProc("GetModuleHandleW")
	pLoadCursor         = user32.NewProc("LoadCursorW")
	pSetWindowText      = user32.NewProc("SetWindowTextW")
	pDialogBoxIndirect  = user32.NewProc("DialogBoxIndirectParamW")
	pEndDialog          = user32.NewProc("EndDialog")
	pGetDlgItem         = user32.NewProc("GetDlgItem")
	pGetDlgItemText     = user32.NewProc("GetDlgItemTextW")
	pSetFocus           = user32.NewProc("SetFocus")
	pMessageBox         = user32.NewProc("MessageBoxW")
	pSetBkColor         = gdi32.NewProc("SetBkColor")
	pCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	pGetSysColorBrush   = user32.NewProc("GetSysColorBrush")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pBitBlt             = gdi32.NewProc("BitBlt")
	pStretchBlt         = gdi32.NewProc("StretchBlt")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pSetStretchBltMode  = gdi32.NewProc("SetStretchBltMode")

	pGetSaveFileName = comdlg32.NewProc("GetSaveFileNameW")
)

const (
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_VISIBLE          = 0x10000000
	WS_CHILD            = 0x40000000
	WS_VSCROLL          = 0x00200000
	WS_TABSTOP          = 0x00010000
	WS_GROUP            = 0x00020000
	WS_BORDER           = 0x00800000
	WS_EX_CLIENTEDGE    = 0x00000200
	ES_MULTILINE        = 0x0004
	ES_AUTOVSCROLL      = 0x0040
	ES_WANTRETURN       = 0x1000
	CBS_DROPDOWNLIST     = 0x0003
	CBS_HASSTRINGS       = 0x0200
	CB_ADDSTRING         = 0x0143
	CB_SETCURSEL         = 0x014E
	CB_GETCURSEL         = 0x0147
	CB_GETLBTEXT         = 0x0148
	SS_BITMAP            = 0x000E
	SS_CENTERIMAGE       = 0x0200
	STM_SETIMAGE         = 0x0172
	IMAGE_BITMAP         = 0
	WM_CREATE            = 0x0001
	WM_DESTROY           = 0x0002
	WM_PAINT             = 0x000F
	WM_COMMAND           = 0x0111
	WM_CLOSE             = 0x0010
	WM_CTLCOLORSTATIC    = 0x0138
	WM_INITDIALOG        = 0x0110
	BN_CLICKED           = 0
	SW_SHOW              = 5
	COLOR_BTNFACE        = 15
	IDC_ARROW            = 32512
	SRCCOPY              = 0x00CC0020
	HALFTONE             = 4
	BS_DEFPUSHBUTTON     = 0x0001
	OFN_OVERWRITEPROMPT  = 0x0002
	OFN_PATHMUSTEXIST    = 0x0800
)

// Control IDs
const (
	IDC_TEXT    = 101
	IDC_COMBO   = 102
	IDC_GENERATE = 103
	IDC_SAVE    = 104
	IDC_VCARD   = 105
	IDC_PREVIEW = 106

	// VCARD dialog
	IDC_VNAME  = 201
	IDC_VPHONE = 202
	IDC_VEMAIL = 203
	IDC_VORG   = 204
	IDC_VADDR  = 205
	IDC_VOK    = 206
	IDC_VCANCEL = 207
)

type WNDCLASSEX struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     syscall.Handle
	HIcon         syscall.Handle
	HCursor       syscall.Handle
	HbrBackground syscall.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       syscall.Handle
}

type MSG struct {
	Hwnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type PAINTSTRUCT struct {
	Hdc         syscall.Handle
	FErase      int32
	RcPaint     struct{ Left, Top, Right, Bottom int32 }
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type BITMAPINFOHEADER struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type BITMAPINFO struct {
	BmiHeader BITMAPINFOHEADER
	BmiColors [1]uint32
}

type OPENFILENAME struct {
	LStructSize     uint32
	HwndOwner       syscall.Handle
	HInstance       syscall.Handle
	LpstrFilter     *uint16
	LpstrCustomFilter *uint16
	NMaxCustFilter  uint32
	NFilterIndex    uint32
	LpstrFile       *uint16
	NMaxFile        uint32
	LpstrFileTitle  *uint16
	NMaxFileTitle   uint32
	LpstrInitialDir *uint16
	LpstrTitle      *uint16
	Flags           uint32
	NFileOffset     uint16
	NFileExtension  uint16
	LpstrDefExt     *uint16
	LCustData       uintptr
	LpfnHook        uintptr
	LpTemplateName  *uint16
	PvReserved      uintptr
	DwReserved      uint32
	FlagsEx         uint32
}

// Global state
var (
	hInstance   syscall.Handle
	hwndMain   syscall.Handle
	hwndText   syscall.Handle
	hwndCombo  syscall.Handle
	hwndPreview syscall.Handle
	lastPNG    []byte
	previewBmp syscall.Handle
	qrImage    image.Image
)

func utf16ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func runGUI() {
	hInstance = getModuleHandle()

	className := utf16ptr("makeQRClass")

	cursor, _, _ := pLoadCursor.Call(0, uintptr(IDC_ARROW))
	bgBrush, _, _ := pGetSysColorBrush.Call(COLOR_BTNFACE)

	wcx := WNDCLASSEX{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEX{})),
		Style:         3, // CS_HREDRAW | CS_VREDRAW
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     hInstance,
		HCursor:       syscall.Handle(cursor),
		HbrBackground: syscall.Handle(bgBrush),
		LpszClassName: className,
	}

	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wcx)))

	hwnd, _, _ := pCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16ptr("makeQR — Generador de QR"))),
		uintptr(WS_OVERLAPPEDWINDOW),
		100, 100, 540, 620,
		0, 0,
		uintptr(hInstance),
		0,
	)
	hwndMain = syscall.Handle(hwnd)

	pShowWindow.Call(hwnd, SW_SHOW)
	pUpdateWindow.Call(hwnd)

	var msg MSG
	for {
		ret, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func getModuleHandle() syscall.Handle {
	h, _, _ := pGetModuleHandle.Call(0)
	return syscall.Handle(h)
}

func createControl(className, text string, style uintptr, x, y, w, h int, id uintptr, parent syscall.Handle) syscall.Handle {
	hwnd, _, _ := pCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(utf16ptr(className))),
		uintptr(unsafe.Pointer(utf16ptr(text))),
		style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		uintptr(parent),
		id,
		uintptr(hInstance),
		0,
	)
	return syscall.Handle(hwnd)
}

func wndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_CREATE:
		// Label
		createControl("STATIC", "Texto / URL:", WS_CHILD|WS_VISIBLE, 10, 10, 200, 20, 0, hwnd)

		// Multiline text
		hwndText = createControl("EDIT", "",
			WS_CHILD|WS_VISIBLE|WS_BORDER|WS_VSCROLL|WS_TABSTOP|ES_MULTILINE|ES_AUTOVSCROLL|ES_WANTRETURN,
			10, 32, 500, 80, IDC_TEXT, hwnd)

		// Resolution label + combo
		createControl("STATIC", "Resolucion:", WS_CHILD|WS_VISIBLE, 10, 122, 75, 22, 0, hwnd)
		hwndCombo = createControl("COMBOBOX", "",
			WS_CHILD|WS_VISIBLE|WS_TABSTOP|CBS_DROPDOWNLIST|CBS_HASSTRINGS,
			88, 120, 80, 200, IDC_COMBO, hwnd)

		sizes := []string{"200", "300", "500", "800", "1000", "2000"}
		for _, s := range sizes {
			pSendMessage.Call(uintptr(hwndCombo), CB_ADDSTRING, 0, uintptr(unsafe.Pointer(utf16ptr(s))))
		}
		pSendMessage.Call(uintptr(hwndCombo), CB_SETCURSEL, 2, 0) // default 500

		// Buttons
		createControl("BUTTON", "VCARD...", WS_CHILD|WS_VISIBLE|WS_TABSTOP, 190, 119, 90, 28, IDC_VCARD, hwnd)
		createControl("BUTTON", "Generar QR", WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_DEFPUSHBUTTON, 300, 119, 100, 28, IDC_GENERATE, hwnd)
		createControl("BUTTON", "Guardar Como...", WS_CHILD|WS_VISIBLE|WS_TABSTOP, 410, 119, 100, 28, IDC_SAVE, hwnd)

		// Preview area (static control for painting)
		hwndPreview = createControl("STATIC", "", WS_CHILD|WS_VISIBLE|SS_BITMAP|SS_CENTERIMAGE,
			10, 155, 500, 420, IDC_PREVIEW, hwnd)

		return 0

	case WM_COMMAND:
		id := int(wParam & 0xFFFF)
		notif := int((wParam >> 16) & 0xFFFF)
		if notif == BN_CLICKED {
			switch id {
			case IDC_GENERATE:
				onGenerate(hwnd)
			case IDC_SAVE:
				onSave(hwnd)
			case IDC_VCARD:
				onVCard(hwnd)
			}
		}
		return 0

	case WM_CTLCOLORSTATIC:
		child := syscall.Handle(lParam)
		if child == hwndPreview && qrImage != nil {
			hdc := syscall.Handle(wParam)
			pSetBkColor.Call(uintptr(hdc), 0x00FFFFFF)
			brush, _, _ := pCreateSolidBrush.Call(0x00FFFFFF)
			return brush
		}

	case WM_PAINT:
		if qrImage != nil {
			paintPreview(hwnd)
			return 0
		}

	case WM_CLOSE:
		if previewBmp != 0 {
			pDeleteObject.Call(uintptr(previewBmp))
		}
		pPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := pDefWindowProc.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return ret
}

func getWindowText(hwnd syscall.Handle) string {
	length, _, _ := pGetWindowTextLen.Call(uintptr(hwnd))
	if length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	pGetWindowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(length+1))
	return syscall.UTF16ToString(buf)
}

func getComboText(hwnd syscall.Handle) string {
	idx, _, _ := pSendMessage.Call(uintptr(hwnd), CB_GETCURSEL, 0, 0)
	buf := make([]uint16, 20)
	pSendMessage.Call(uintptr(hwnd), CB_GETLBTEXT, idx, uintptr(unsafe.Pointer(&buf[0])))
	return syscall.UTF16ToString(buf)
}

func msgBox(hwnd syscall.Handle, text, title string, flags uint32) {
	pMessageBox.Call(uintptr(hwnd), uintptr(unsafe.Pointer(utf16ptr(text))), uintptr(unsafe.Pointer(utf16ptr(title))), uintptr(flags))
}

func onGenerate(hwnd syscall.Handle) {
	text := getWindowText(hwndText)
	if text == "" {
		msgBox(hwnd, "Escribe algo para generar el QR.", "Aviso", 0x40)
		return
	}

	sizeStr := getComboText(hwndCombo)
	size, _ := strconv.Atoi(sizeStr)
	if size == 0 {
		size = 500
	}

	data, err := GenerateQR(text, size)
	if err != nil {
		msgBox(hwnd, "Error generando QR: "+err.Error(), "Error", 0x10)
		return
	}
	lastPNG = data

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		msgBox(hwnd, "Error decodificando imagen: "+err.Error(), "Error", 0x10)
		return
	}
	qrImage = img

	updatePreview()
}

func updatePreview() {
	if qrImage == nil {
		return
	}

	if previewBmp != 0 {
		pDeleteObject.Call(uintptr(previewBmp))
		previewBmp = 0
	}

	// Create HBITMAP from image, scaled to preview size (400x400)
	const previewSize = 400
	bounds := qrImage.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()

	// Create source DIB
	srcHdc, _, _ := pCreateCompatibleDC.Call(0)
	srcBmi := BITMAPINFO{
		BmiHeader: BITMAPINFOHEADER{
			BiSize:     uint32(unsafe.Sizeof(BITMAPINFOHEADER{})),
			BiWidth:    int32(srcW),
			BiHeight:   -int32(srcH), // top-down
			BiPlanes:   1,
			BiBitCount: 32,
		},
	}
	var srcBits unsafe.Pointer
	srcBmp, _, _ := pCreateDIBSection.Call(srcHdc, uintptr(unsafe.Pointer(&srcBmi)), 0, uintptr(unsafe.Pointer(&srcBits)), 0, 0)
	pSelectObject.Call(srcHdc, srcBmp)

	// Copy pixels
	pixels := (*[1 << 28]byte)(srcBits)[:srcW*srcH*4:srcW*srcH*4]
	for y := 0; y < srcH; y++ {
		for x := 0; x < srcW; x++ {
			r, g, b, a := qrImage.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			off := (y*srcW + x) * 4
			pixels[off+0] = byte(b >> 8) // BGRA
			pixels[off+1] = byte(g >> 8)
			pixels[off+2] = byte(r >> 8)
			pixels[off+3] = byte(a >> 8)
		}
	}

	// Create destination DIB (preview sized)
	dstHdc, _, _ := pCreateCompatibleDC.Call(0)
	dstBmi := BITMAPINFO{
		BmiHeader: BITMAPINFOHEADER{
			BiSize:     uint32(unsafe.Sizeof(BITMAPINFOHEADER{})),
			BiWidth:    previewSize,
			BiHeight:   -previewSize,
			BiPlanes:   1,
			BiBitCount: 32,
		},
	}
	var dstBits unsafe.Pointer
	dstBmp, _, _ := pCreateDIBSection.Call(dstHdc, uintptr(unsafe.Pointer(&dstBmi)), 0, uintptr(unsafe.Pointer(&dstBits)), 0, 0)
	pSelectObject.Call(dstHdc, dstBmp)

	// Fill white background
	dstPixels := (*[1 << 28]byte)(dstBits)[:previewSize*previewSize*4:previewSize*previewSize*4]
	for i := 0; i < len(dstPixels); i += 4 {
		dstPixels[i] = 0xFF
		dstPixels[i+1] = 0xFF
		dstPixels[i+2] = 0xFF
		dstPixels[i+3] = 0xFF
	}

	// StretchBlt
	pSetStretchBltMode.Call(dstHdc, HALFTONE)
	pStretchBlt.Call(dstHdc, 0, 0, previewSize, previewSize,
		srcHdc, 0, 0, uintptr(srcW), uintptr(srcH), SRCCOPY)

	// Cleanup source
	pDeleteDC.Call(srcHdc)
	pDeleteObject.Call(srcBmp)
	pDeleteDC.Call(dstHdc)

	previewBmp = syscall.Handle(dstBmp)

	// Set bitmap on static control
	pSendMessage.Call(uintptr(hwndPreview), STM_SETIMAGE, IMAGE_BITMAP, uintptr(dstBmp))
	pInvalidateRect.Call(uintptr(hwndMain), 0, 1)
}

func paintPreview(hwnd syscall.Handle) {
	var ps PAINTSTRUCT
	pBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	pEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
}

func onSave(hwnd syscall.Handle) {
	if lastPNG == nil {
		msgBox(hwnd, "Genera un QR primero.", "Aviso", 0x40)
		return
	}

	fileBuf := make([]uint16, 260)
	// Default filename
	copy(fileBuf, syscall.StringToUTF16("qr.png"))

	// Build filter manually — StringToUTF16 truncates at first \x00
	filter := buildFilter([]string{"PNG (*.png)", "*.png", "Todos (*.*)", "*.*"})

	ofn := OPENFILENAME{
		LStructSize: uint32(unsafe.Sizeof(OPENFILENAME{})),
		HwndOwner:   hwnd,
		LpstrFilter: &filter[0],
		LpstrFile:   &fileBuf[0],
		NMaxFile:    260,
		Flags:       OFN_OVERWRITEPROMPT | OFN_PATHMUSTEXIST,
		LpstrDefExt: utf16ptr("png"),
		LpstrTitle:  utf16ptr("Guardar QR como..."),
	}

	ret, _, _ := pGetSaveFileName.Call(uintptr(unsafe.Pointer(&ofn)))
	if ret == 0 {
		return
	}

	path := syscall.UTF16ToString(fileBuf[:])
	if err := os.WriteFile(path, lastPNG, 0644); err != nil {
		msgBox(hwnd, "Error guardando: "+err.Error(), "Error", 0x10)
		return
	}
	msgBox(hwnd, "QR guardado en:\n"+path, "OK", 0x40)
}

// VCARD dialog using DialogBoxIndirectParam with in-memory template
func onVCard(hwnd syscall.Handle) {
	tmpl := buildVCardDialogTemplate()
	ret, _, _ := pDialogBoxIndirect.Call(
		uintptr(hInstance),
		uintptr(unsafe.Pointer(&tmpl[0])),
		uintptr(hwnd),
		syscall.NewCallback(vcardDlgProc),
		0,
	)
	_ = ret
}

func vcardDlgProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_INITDIALOG:
		// Set placeholder-like text
		pSetWindowText.Call(uintptr(getDlgItem(hwnd, IDC_VNAME)), uintptr(unsafe.Pointer(utf16ptr(""))))
		pSetFocus.Call(uintptr(getDlgItem(hwnd, IDC_VNAME)))
		return 1

	case WM_COMMAND:
		id := int(wParam & 0xFFFF)
		switch id {
		case IDC_VOK:
			name := getDlgItemText(hwnd, IDC_VNAME)
			phone := getDlgItemText(hwnd, IDC_VPHONE)
			email := getDlgItemText(hwnd, IDC_VEMAIL)
			org := getDlgItemText(hwnd, IDC_VORG)
			addr := getDlgItemText(hwnd, IDC_VADDR)

			if name == "" {
				msgBox(hwnd, "El nombre es obligatorio.", "Aviso", 0x40)
				return 1
			}

			vc := BuildVCard(name, phone, email, org, addr)
			pSetWindowText.Call(uintptr(hwndText), uintptr(unsafe.Pointer(utf16ptr(vc))))
			pEndDialog.Call(uintptr(hwnd), 1)
			return 1
		case IDC_VCANCEL:
			pEndDialog.Call(uintptr(hwnd), 0)
			return 1
		}

	case WM_CLOSE:
		pEndDialog.Call(uintptr(hwnd), 0)
		return 1
	}
	return 0
}

func getDlgItem(hwnd syscall.Handle, id int) syscall.Handle {
	h, _, _ := pGetDlgItem.Call(uintptr(hwnd), uintptr(id))
	return syscall.Handle(h)
}

func getDlgItemText(hwnd syscall.Handle, id int) string {
	buf := make([]uint16, 512)
	pGetDlgItemText.Call(uintptr(hwnd), uintptr(id), uintptr(unsafe.Pointer(&buf[0])), 512)
	return strings.TrimSpace(syscall.UTF16ToString(buf))
}

// Build DLGTEMPLATE + items in memory for the VCARD dialog
func buildVCardDialogTemplate() []byte {
	var buf bytes.Buffer

	// DLGTEMPLATE (aligned to DWORD)
	// style: DS_MODALFRAME | WS_POPUP | WS_CAPTION | WS_SYSMENU | DS_SETFONT
	style := uint32(0x80000000 | 0x00C00000 | 0x00080000 | 0x10000000 | 0x40)
	binary.Write(&buf, binary.LittleEndian, style)        // style
	binary.Write(&buf, binary.LittleEndian, uint32(0))     // dwExtendedStyle
	binary.Write(&buf, binary.LittleEndian, uint16(12))    // cdit (12 controls: 5 labels + 5 edits + 2 buttons)
	binary.Write(&buf, binary.LittleEndian, int16(50))     // x
	binary.Write(&buf, binary.LittleEndian, int16(50))     // y
	binary.Write(&buf, binary.LittleEndian, int16(220))    // cx
	binary.Write(&buf, binary.LittleEndian, int16(160))    // cy
	binary.Write(&buf, binary.LittleEndian, uint16(0))     // menu
	binary.Write(&buf, binary.LittleEndian, uint16(0))     // class
	writeUTF16(&buf, "Datos VCARD")                        // title
	// DS_SETFONT font
	binary.Write(&buf, binary.LittleEndian, uint16(9))     // font size
	writeUTF16(&buf, "Segoe UI")                           // font name

	labels := []struct{ text string; y int16 }{
		{"Nombre:", 10}, {"Telefono:", 34}, {"Email:", 58}, {"Empresa:", 82}, {"Direccion:", 106},
	}
	ids := []uint16{IDC_VNAME, IDC_VPHONE, IDC_VEMAIL, IDC_VORG, IDC_VADDR}

	for i, l := range labels {
		alignDWORD(&buf)
		addDlgItem(&buf, WS_CHILD|WS_VISIBLE, int16(8), l.y, int16(50), int16(14), 0, 0x0082, l.text)
		alignDWORD(&buf)
		addDlgItem(&buf, WS_CHILD|WS_VISIBLE|WS_BORDER|WS_TABSTOP, int16(62), l.y-2, int16(150), int16(16), ids[i], 0x0081, "")
	}

	// OK button
	alignDWORD(&buf)
	addDlgItem(&buf, WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_DEFPUSHBUTTON, int16(80), int16(132), int16(60), int16(18), IDC_VOK, 0x0080, "Aceptar")

	// Cancel button
	alignDWORD(&buf)
	addDlgItem(&buf, WS_CHILD|WS_VISIBLE|WS_TABSTOP, int16(148), int16(132), int16(60), int16(18), IDC_VCANCEL, 0x0080, "Cancelar")

	return buf.Bytes()
}

func addDlgItem(buf *bytes.Buffer, style uint32, x, y, cx, cy int16, id uint16, class uint16, text string) {
	binary.Write(buf, binary.LittleEndian, style)         // style
	binary.Write(buf, binary.LittleEndian, uint32(0))      // exstyle
	binary.Write(buf, binary.LittleEndian, x)
	binary.Write(buf, binary.LittleEndian, y)
	binary.Write(buf, binary.LittleEndian, cx)
	binary.Write(buf, binary.LittleEndian, cy)
	binary.Write(buf, binary.LittleEndian, id)
	binary.Write(buf, binary.LittleEndian, uint16(0xFFFF)) // class atom marker
	binary.Write(buf, binary.LittleEndian, class)          // class atom
	writeUTF16(buf, text)                                  // title
	binary.Write(buf, binary.LittleEndian, uint16(0))      // extra count
}

func writeUTF16(buf *bytes.Buffer, s string) {
	u := syscall.StringToUTF16(s)
	for _, c := range u {
		binary.Write(buf, binary.LittleEndian, c)
	}
}

func alignDWORD(buf *bytes.Buffer) {
	for buf.Len()%4 != 0 {
		buf.WriteByte(0)
	}
}

// buildFilter builds a null-separated UTF-16 filter for OPENFILENAME.
// pairs are alternating display/pattern: ["PNG (*.png)", "*.png", ...]
// Terminated with double null.
func buildFilter(pairs []string) []uint16 {
	var result []uint16
	for _, s := range pairs {
		u := syscall.StringToUTF16(s) // includes trailing \0
		result = append(result, u...)
	}
	result = append(result, 0) // extra null terminator
	return result
}
