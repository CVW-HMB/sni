//go:build darwin

package power

/*
#cgo darwin CFLAGS: -x objective-c -fobjc-arc
#cgo darwin LDFLAGS: -framework Foundation
#include <stdlib.h>
#import <Foundation/Foundation.h>

// beginActivity takes a process-level activity assertion and retains the
// returned token so the assertion lives for the entire lifetime of the
// process. The token is intentionally never released; the OS drops it when
// the process exits.
static void beginActivity(const char *reason) {
    NSString *r = [NSString stringWithUTF8String:reason];
    // NSActivityUserInitiatedAllowingIdleSystemSleep disables App Nap so this
    // background, window-less process keeps servicing USB promptly, while still
    // allowing the machine to sleep normally when the user walks away.
    NSActivityOptions opts = NSActivityUserInitiatedAllowingIdleSystemSleep;
    id token = [[NSProcessInfo processInfo] beginActivityWithOptions:opts reason:r];
    CFBridgingRetain(token);
}
*/
import "C"

import "unsafe"

// DisableAppNap asks macOS to keep this process out of App Nap for its entire
// lifetime.
//
// App Nap throttles and coalesces the timers and threads of a background,
// window-less application. SNI presents only a status-bar (tray) icon with no
// window, so macOS is free to nap it while a game is in the foreground. A
// napped SNI stops servicing the FX Pak Pro's USB serial stream promptly, which
// makes the device appear to stop responding (reads return zero bytes, writes
// stall) until SNI is restarted. Holding a user-initiated activity assertion
// prevents that.
func DisableAppNap(reason string) {
	cReason := C.CString(reason)
	defer C.free(unsafe.Pointer(cReason))
	C.beginActivity(cReason)
}
