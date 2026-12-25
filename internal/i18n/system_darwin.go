package i18n

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>
static char *preferredLanguage(void) {
    @autoreleasepool {
        NSString *lang = NSLocale.preferredLanguages.firstObject ?: @"en";
        return strdup(lang.UTF8String);
    }
}
*/
import "C"

import "unsafe"

func systemLanguage() string {
	lang := C.preferredLanguage()
	defer C.free(unsafe.Pointer(lang))
	return C.GoString(lang)
}
