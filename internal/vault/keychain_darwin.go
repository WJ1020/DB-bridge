package vault

// Use Security.framework in the signed app process. No command-line utility
// reads the secret, and no credential is copied through a child process.

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Security -framework Foundation
#import <Foundation/Foundation.h>
#import <Security/Security.h>

static NSDictionary *key(const char *service, const char *account) {
    return @{(__bridge id)kSecClass: (__bridge id)kSecClassGenericPassword,
             (__bridge id)kSecAttrAccount: @(account),
             (__bridge id)kSecAttrService: @(service)};
}
static OSStatus readItem(const char *service, const char *account, char **out) {
    @autoreleasepool {
        NSMutableDictionary *q = [key(service, account) mutableCopy];
        q[(__bridge id)kSecReturnData] = @YES;
        q[(__bridge id)kSecMatchLimit] = (__bridge id)kSecMatchLimitOne;
        CFTypeRef result = NULL;
        OSStatus status = SecItemCopyMatching((__bridge CFDictionaryRef)q, &result);
        if (status != errSecSuccess) return status;
        NSData *data = CFBridgingRelease(result);
        NSString *s = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
        if (!s) return errSecDecode;
        *out = strdup(s.UTF8String);
        return *out ? errSecSuccess : errSecAllocate;
    }
}
static OSStatus writeItem(const char *service, const char *account, const char *value) {
    @autoreleasepool {
        NSDictionary *q = key(service, account);
        NSDictionary *attrs = @{(__bridge id)kSecValueData: [@(value) dataUsingEncoding:NSUTF8StringEncoding]};
        OSStatus status = SecItemUpdate((__bridge CFDictionaryRef)q, (__bridge CFDictionaryRef)attrs);
        if (status != errSecItemNotFound) return status;
        NSMutableDictionary *item = [q mutableCopy];
        [item addEntriesFromDictionary:attrs];
        return SecItemAdd((__bridge CFDictionaryRef)item, NULL);
    }
}
static OSStatus removeItem(const char *service, const char *account) {
    @autoreleasepool {
        return SecItemDelete((__bridge CFDictionaryRef)key(service, account));
    }
}
static void clearString(char *value) {
    if (value) { volatile char *p = value; while (*p) *p++ = 0; free(value); }
}
*/
import "C"

import "unsafe"

func (System) Get(id string) (string, error) {
	s, k := C.CString(service), C.CString(id)
	defer C.free(unsafe.Pointer(s))
	defer C.free(unsafe.Pointer(k))
	var out *C.char
	status := C.readItem(s, k, &out)
	if status == C.errSecItemNotFound {
		return "", ErrMissing
	}
	if status != C.errSecSuccess {
		return "", ErrLocked
	}
	defer C.clearString(out)
	return C.GoString(out), nil
}
func (System) Set(id, value string) error {
	s, k, v := C.CString(service), C.CString(id), C.CString(value)
	defer C.free(unsafe.Pointer(s))
	defer C.free(unsafe.Pointer(k))
	defer C.clearString(v)
	if C.writeItem(s, k, v) != C.errSecSuccess {
		return ErrLocked
	}
	return nil
}
func (System) Delete(id string) error {
	s, k := C.CString(service), C.CString(id)
	defer C.free(unsafe.Pointer(s))
	defer C.free(unsafe.Pointer(k))
	status := C.removeItem(s, k)
	if status != C.errSecSuccess && status != C.errSecItemNotFound {
		return ErrLocked
	}
	return nil
}
