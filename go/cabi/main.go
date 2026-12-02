// Command cabi builds the LCL engine as a C shared library (liblayrz_lcl) for Python ctypes.
package main

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

// LclPerform evaluates an LCL request and returns the JSON result as a newly allocated C string.
//
// input is a NUL-terminated UTF-8 JSON object:
//
//	{"script": str, "sensors": {}, "previous_sensors": {}, "payload": {}, "asset_constants": {},
//	 "custom_fields": {}, "sdk_version": str}
//
// The result is exactly what LclCore.perform() returned in Python, or the JSON string
// "Invalid arguments - <message>" for malformed input or any internal failure.
//
// Memory ownership: the returned pointer is allocated with C malloc and owned by the caller, which must pass it
// to LclFree exactly once. A NULL input yields an error string, never NULL.
//
//export LclPerform
func LclPerform(input *C.char) *C.char {
	var data []byte
	if input != nil {
		data = []byte(C.GoString(input))
	}
	return C.CString(perform(data))
}

// LclFree releases a string returned by LclPerform. Passing NULL is a no-op.
//
//export LclFree
func LclFree(p *C.char) {
	if p != nil {
		C.free(unsafe.Pointer(p))
	}
}

func main() {}
