// Package native handles platform-specific desktop controls outside the webview.
package native

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -fblocks
#cgo LDFLAGS: -framework AppKit -framework UniformTypeIdentifiers
#import <AppKit/AppKit.h>

// Wails 2 assigns English titles to its built-in role menus. Keep the original
// target, selector and keyboard shortcut for each command. Native text editing
// and the Cmd+Q shutdown handler therefore still run in the correct responder.
static void translateMenu(NSMenu *menu, BOOL zh) {
    NSDictionary *actions = @{
        @"hide:": @[@"Hide DB Bridge", @"隐藏 DB Bridge"],
        @"hideOtherApplications:": @[@"Hide Others", @"隐藏其他应用"],
        @"unhideAllApplications:": @[@"Show All", @"全部显示"],
        @"Quit": @[@"Quit DB Bridge", @"退出 DB Bridge"],
        @"terminate:": @[@"Quit DB Bridge", @"退出 DB Bridge"],
        @"undo:": @[@"Undo", @"撤销"], @"redo:": @[@"Redo", @"重做"],
        @"cut:": @[@"Cut", @"剪切"], @"copy:": @[@"Copy", @"复制"],
        @"paste:": @[@"Paste", @"粘贴"], @"pasteAsRichText:": @[@"Paste and Match Style", @"粘贴并匹配样式"],
        @"delete:": @[@"Delete", @"删除"], @"selectAll:": @[@"Select All", @"全选"],
        @"startSpeaking:": @[@"Start Speaking", @"开始朗读"], @"stopSpeaking:": @[@"Stop Speaking", @"停止朗读"],
        @"performMiniaturize:": @[@"Minimize", @"最小化"], @"performZoom:": @[@"Zoom", @"缩放"],
        @"enterFullScreenMode:": @[@"Full Screen", @"全屏幕"]
    };
    NSArray *headers = @[@[@"Edit", @"编辑"], @[@"Window", @"窗口"], @[@"Speech", @"语音"]];
    for (NSMenuItem *item in menu.itemArray) {
        if (item.submenu) {
            for (NSArray *pair in headers) {
                if ([pair containsObject:item.title] || [pair containsObject:item.submenu.title]) {
                    item.title = pair[zh ? 1 : 0];
                    item.submenu.title = item.title;
                    break;
                }
            }
            translateMenu(item.submenu, zh);
        } else if (item.action) {
            NSArray *pair = actions[NSStringFromSelector(item.action)];
            if (pair) item.title = pair[zh ? 1 : 0];
        }
    }
}

static void localizeMenu(int chinese) {
    dispatch_async(dispatch_get_main_queue(), ^{
        translateMenu(NSApp.mainMenu, chinese != 0);
    });
}
*/
import "C"

func LocalizeMenu(locale string) {
	if locale == "zh" {
		C.localizeMenu(1)
	} else {
		C.localizeMenu(0)
	}
}
