package main

/*
#include <jni.h>
#include <stdlib.h>
static jstring makeString(JNIEnv* env, char* s) { return (*env)->NewStringUTF(env,s); }
*/
import "C"
import (
	"net"
	"sync"
	"unsafe"
)

var mobileMu sync.Mutex
var mobileHost *wifiRoom

//export Java_com_music_nova_data_listentogether_WifiHost_startNative
func Java_com_music_nova_data_listentogether_WifiHost_startNative(env *C.JNIEnv, self C.jobject, addr C.jint) C.jstring {
	mobileMu.Lock()
	defer mobileMu.Unlock()
	if mobileHost != nil {
		mobileHost.stop()
	}
	ip := net.IPv4(byte(addr>>24), byte(addr>>16), byte(addr>>8), byte(addr))
	var err error
	mobileHost, err = startWifi(ip)
	value := ""
	if err == nil {
		value = mobileHost.base
		go heartbeatUntil(mobileHost.done)
	}
	result := C.CString(value)
	defer C.free(unsafe.Pointer(result))
	return C.makeString(env, result)
}

//export Java_com_music_nova_data_listentogether_WifiHost_stopNative
func Java_com_music_nova_data_listentogether_WifiHost_stopNative(env *C.JNIEnv, self C.jobject) {
	mobileMu.Lock()
	defer mobileMu.Unlock()
	if mobileHost != nil {
		mobileHost.stop()
		mobileHost = nil
	}
}

// Android hosts only the explicitly started Wi-Fi room. Do not link server routes.
func main() {}
