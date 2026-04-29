package scanner

/*
#include <string.h>
*/
import "C"
import "unsafe"

func cStringUnsafe(p *C.char) string {
	n := int(C.strlen(p))
	if n == 0 {
		return ""
	}
	return unsafe.String((*byte)(unsafe.Pointer(p)), n)
}

//export goOnFile
func goOnFile(cRoot *C.char, cPath *C.char, size C.long) C.int {
	s := globalScanner
	fm := FileMeta{
		Root: C.GoString(cRoot),
		Path: cStringUnsafe(cPath),
		Size: int64(size),
	}
	s.events <- fm
	return 0
}

//export goOnDone
func goOnDone(_ *C.char) {
}
