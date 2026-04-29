package scanner

/*
#cgo linux,amd64   LDFLAGS: -L${SRCDIR}/../capi -lscanner_linux_amd64 -lpthread
#cgo darwin,amd64  LDFLAGS: -L${SRCDIR}/../capi -lscanner_darwin_amd64
#cgo darwin,arm64  LDFLAGS: -L${SRCDIR}/../capi -lscanner_darwin_arm64
#cgo windows,amd64 LDFLAGS: -L${SRCDIR}/../capi -lscanner_windows_amd64 -lwinpthread
#include "../capi/scanner.h"
#include <stdlib.h>

extern int  goOnFile(char* root, char* path, long size);
extern void goOnDone(char* root);

static void doInitCallbacks(void) {
	scanner_set_callbacks((on_file_cb)goOnFile, (on_done_cb)goOnDone);
}
*/
import "C"
import "unsafe"

func cInitCallbacks() {
	C.doInitCallbacks()
}

func cStartScan(root string) {
	cs := C.CString(root)
	C.scanner_start(cs)
	C.free(unsafe.Pointer(cs))
}

func cStopScan(root string) {
	cs := C.CString(root)
	C.scanner_stop(cs)
	C.free(unsafe.Pointer(cs))
}

func cResumeScan(root string) {
	cs := C.CString(root)
	C.scanner_resume(cs)
	C.free(unsafe.Pointer(cs))
}
