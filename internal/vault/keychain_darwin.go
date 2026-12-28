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

import (
	"errors"
	"unsafe"
)

var (
	errInteraction = errors.New("当前进程无法显示钥匙串授权提示，请在 DB Bridge 的连接列表中测试后重试")
	errAuth        = errors.New("钥匙串授权失败，请在 DB Bridge 的连接列表中测试并核对授权")
	errCanceled    = errors.New("已取消钥匙串授权，请重试")
	errUnavailable = errors.New("macOS 钥匙串服务不可用，请检查登录会话后重试")
	errIdentity    = errors.New("macOS 无法验证应用身份，请核对安装来源和客户端路径，完全退出 DB Bridge 与 AI 客户端后重新打开")
	errEntitlement = errors.New("应用缺少钥匙串访问权限，请检查应用签名和权限配置")
	errKeychain    = errors.New("macOS 钥匙串操作失败，请稍后重试")
)

// Return only fixed, localizable messages. An authorization failure does not
// establish that the keychain is locked or that an upgrade caused it.
func keychainError(status C.OSStatus) error {
	switch status {
	case C.errSecSuccess:
		return nil
	case C.errSecItemNotFound:
		return ErrMissing
	case C.errSecInteractionNotAllowed:
		return errInteraction
	case C.errSecAuthFailed:
		return errAuth
	case C.errSecUserCanceled:
		return errCanceled
	case C.errSecNotAvailable:
		return errUnavailable
	case C.errSecMissingEntitlement:
		return errEntitlement
	case C.errSecCSBadObjectFormat, C.errSecCSBadMainExecutable, C.errSecCSReqFailed,
		C.errSecCSGuestInvalid, C.errSecCSStaticCodeChanged, C.errSecCSStaticCodeNotFound,
		C.errSecCSUnsigned, C.errSecCSSignatureFailed, C.errSecCSSignatureInvalid,
		C.errSecCSSignatureNotVerifiable, C.errSecCSSignatureUntrusted:
		return errIdentity
	default:
		return errKeychain
	}
}

func keychainDeleteError(status C.OSStatus) error {
	if status == C.errSecItemNotFound {
		return nil
	}
	return keychainError(status)
}

func (System) Get(id string) (string, error) {
	s, k := C.CString(service), C.CString(id)
	defer C.free(unsafe.Pointer(s))
	defer C.free(unsafe.Pointer(k))
	var out *C.char
	if err := keychainError(C.readItem(s, k, &out)); err != nil {
		return "", err
	}
	defer C.clearString(out)
	return C.GoString(out), nil
}
func (System) Set(id, value string) error {
	s, k, v := C.CString(service), C.CString(id), C.CString(value)
	defer C.free(unsafe.Pointer(s))
	defer C.free(unsafe.Pointer(k))
	defer C.clearString(v)
	return keychainError(C.writeItem(s, k, v))
}
func (System) Delete(id string) error {
	s, k := C.CString(service), C.CString(id)
	defer C.free(unsafe.Pointer(s))
	defer C.free(unsafe.Pointer(k))
	return keychainDeleteError(C.removeItem(s, k))
}
