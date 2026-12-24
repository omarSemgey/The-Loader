package gui

/*
#cgo LDFLAGS: -framework Cocoa
void installURLHandler(void);
*/
import "C"

var onOpenURL func(string)

//export goOpenURL
func goOpenURL(url *C.char) {
	if onOpenURL != nil {
		onOpenURL(C.GoString(url))
	}
}

func installURLHandler(handle func(string)) {
	onOpenURL = handle
	C.installURLHandler()
}
