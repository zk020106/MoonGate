//go:build windows

package bastion

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var (
	modUser32               = syscall.NewLazyDLL("user32.dll")
	modGdi32                = syscall.NewLazyDLL("gdi32.dll")
	modShell32              = syscall.NewLazyDLL("shell32.dll")
	procPrivateExtractIcons = modUser32.NewProc("PrivateExtractIconsW")
	procGetIconInfo         = modUser32.NewProc("GetIconInfo")
	procDestroyIcon         = modUser32.NewProc("DestroyIcon")
	procGetDC               = modUser32.NewProc("GetDC")
	procReleaseDC           = modUser32.NewProc("ReleaseDC")
	procGetObjectW          = modGdi32.NewProc("GetObjectW")
	procGetDIBits           = modGdi32.NewProc("GetDIBits")
	procDeleteObject        = modGdi32.NewProc("DeleteObject")
	procSHGetFileInfoW      = modShell32.NewProc("SHGetFileInfoW")
)

type winIconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type winBitmap struct {
	Type       int32
	Width      int32
	Height     int32
	WidthBytes int32
	Planes     uint16
	BitsPixel  uint16
	Bits       uintptr
}

type winBitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type winSHFileInfoW struct {
	HIcon         uintptr
	IIcon         int32
	Attributes    uint32
	DisplayName   [260]uint16
	TypeName      [80]uint16
}

const (
	shgfiIcon      = 0x000000100
	shgfiLargeIcon = 0x000000000
	dibRGBColors   = 0
)

var iconPNGCache sync.Map // key: path|size|mtimeUnixNano -> []byte (PNG)

// ExtractExeIconPNG extracts a crisp 64x64 RGBA PNG from a Windows executable.
// Results are cached in memory by file path, size, and modification time.
func ExtractExeIconPNG(exePath string) []byte {
	exePath = strings.TrimSpace(strings.Trim(exePath, `"`))
	if exePath == "" {
		return nil
	}
	info, err := os.Stat(exePath)
	if err != nil || info.IsDir() {
		return nil
	}
	cacheKey := fmt.Sprintf("%s|%d|%d", strings.ToLower(exePath), info.Size(), info.ModTime().UnixNano())
	if v, ok := iconPNGCache.Load(cacheKey); ok {
		return v.([]byte)
	}

	pngBytes := extractIconAsPNG(exePath, 64)
	iconPNGCache.Store(cacheKey, pngBytes)
	return pngBytes
}

// ExtractExeIconDataURL extracts a crisp 64x64 RGBA PNG data URL from a Windows executable.
func ExtractExeIconDataURL(exePath string) string {
	b := ExtractExeIconPNG(exePath)
	if len(b) == 0 {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
}

func extractIconAsPNG(exePath string, desiredSize int) []byte {
	pathPtr, err := syscall.UTF16PtrFromString(exePath)
	if err != nil {
		return nil
	}

	var hIcon uintptr
	var iconID uint32
	ret, _, _ := procPrivateExtractIcons.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		uintptr(desiredSize),
		uintptr(desiredSize),
		uintptr(unsafe.Pointer(&hIcon)),
		uintptr(unsafe.Pointer(&iconID)),
		1,
		0,
	)
	if ret == 0 || hIcon == 0 {
		var shfi winSHFileInfoW
		r, _, _ := procSHGetFileInfoW.Call(
			uintptr(unsafe.Pointer(pathPtr)),
			0,
			uintptr(unsafe.Pointer(&shfi)),
			unsafe.Sizeof(shfi),
			shgfiIcon|shgfiLargeIcon,
		)
		if r == 0 || shfi.HIcon == 0 {
			return nil
		}
		hIcon = shfi.HIcon
	}
	defer procDestroyIcon.Call(hIcon)

	var ii winIconInfo
	if r, _, _ := procGetIconInfo.Call(hIcon, uintptr(unsafe.Pointer(&ii))); r == 0 {
		return nil
	}
	if ii.HbmMask != 0 {
		defer procDeleteObject.Call(ii.HbmMask)
	}
	if ii.HbmColor != 0 {
		defer procDeleteObject.Call(ii.HbmColor)
	}
	if ii.HbmColor == 0 {
		return nil
	}

	var bm winBitmap
	if r, _, _ := procGetObjectW.Call(ii.HbmColor, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); r == 0 {
		return nil
	}
	w := int(bm.Width)
	h := int(bm.Height)
	if w <= 0 || h <= 0 || w > 512 || h > 512 {
		return nil
	}

	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return nil
	}
	defer procReleaseDC.Call(0, hdc)

	bmi := winBitmapInfoHeader{
		Size:        uint32(unsafe.Sizeof(winBitmapInfoHeader{})),
		Width:       int32(w),
		Height:      -int32(h), // negative height = top-down DIB
		Planes:      1,
		BitCount:    32,
		Compression: 0, // BI_RGB
	}

	colorPix := make([]byte, w*h*4)
	lines, _, _ := procGetDIBits.Call(
		hdc,
		ii.HbmColor,
		0,
		uintptr(h),
		uintptr(unsafe.Pointer(&colorPix[0])),
		uintptr(unsafe.Pointer(&bmi)),
		dibRGBColors,
	)
	if lines == 0 {
		return nil
	}

	hasAlpha := false
	for i := 3; i < len(colorPix); i += 4 {
		if colorPix[i] != 0 {
			hasAlpha = true
			break
		}
	}

	// Legacy 24-bit icons have all-zero alpha channel; reconstruct alpha from hbmMask.
	if !hasAlpha && ii.HbmMask != 0 {
		maskPix := make([]byte, w*h*4)
		mLines, _, _ := procGetDIBits.Call(
			hdc,
			ii.HbmMask,
			0,
			uintptr(h),
			uintptr(unsafe.Pointer(&maskPix[0])),
			uintptr(unsafe.Pointer(&bmi)),
			dibRGBColors,
		)
		if mLines > 0 {
			for i := 0; i < len(colorPix); i += 4 {
				// AND mask: 0 = opaque, non-zero (white) = transparent
				if maskPix[i] == 0 {
					colorPix[i+3] = 255
				} else {
					colorPix[i+3] = 0
				}
			}
		} else {
			for i := 3; i < len(colorPix); i += 4 {
				colorPix[i] = 255
			}
		}
	}

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(colorPix); i += 4 {
		// Convert BGRA -> RGBA
		img.Pix[i+0] = colorPix[i+2]
		img.Pix[i+1] = colorPix[i+1]
		img.Pix[i+2] = colorPix[i+0]
		img.Pix[i+3] = colorPix[i+3]
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}
