#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>
#import <CoreGraphics/CoreGraphics.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

extern void booklexSelectionMonitorCallback(void);

static id booklexMouseDownMonitor = nil;
static id booklexMouseUpMonitor = nil;
static NSPoint booklexLastMouseDownPoint = {0, 0};
static NSTimeInterval booklexLastMouseDownTime = 0;
static int booklexMouseClickCount = 0;

static char *booklex_copy_utf8(NSString *string) {
    if (string == nil) {
        return NULL;
    }
    const char *utf8 = [string UTF8String];
    if (utf8 == NULL) {
        return NULL;
    }
    return strdup(utf8);
}

char *booklex_ax_selected_text(void) {
    @autoreleasepool {
        AXUIElementRef systemWide = AXUIElementCreateSystemWide();
        if (systemWide == NULL) {
            return NULL;
        }
        AXUIElementSetMessagingTimeout(systemWide, 0.5f);

        CFTypeRef focusedApp = NULL;
        AXError err = AXUIElementCopyAttributeValue(systemWide, kAXFocusedApplicationAttribute, &focusedApp);
        CFRelease(systemWide);
        if (err != kAXErrorSuccess || focusedApp == NULL) {
            return NULL;
        }
        if (CFGetTypeID(focusedApp) != AXUIElementGetTypeID()) {
            CFRelease(focusedApp);
            return NULL;
        }
        AXUIElementRef appElement = (AXUIElementRef)focusedApp;
        AXUIElementSetMessagingTimeout(appElement, 0.5f);

        CFTypeRef focusedElement = NULL;
        err = AXUIElementCopyAttributeValue(appElement, kAXFocusedUIElementAttribute, &focusedElement);
        CFRelease(appElement);
        if (err != kAXErrorSuccess || focusedElement == NULL) {
            return NULL;
        }
        if (CFGetTypeID(focusedElement) != AXUIElementGetTypeID()) {
            CFRelease(focusedElement);
            return NULL;
        }
        AXUIElementRef element = (AXUIElementRef)focusedElement;
        AXUIElementSetMessagingTimeout(element, 0.5f);

        char *result = NULL;
        CFTypeRef selected = NULL;
        err = AXUIElementCopyAttributeValue(element, kAXSelectedTextAttribute, &selected);
        if (err == kAXErrorSuccess && selected != NULL) {
            if (CFGetTypeID(selected) == CFStringGetTypeID()) {
                result = booklex_copy_utf8((NSString *)selected);
            }
            CFRelease(selected);
        }
        CFRelease(element);
        return result;
    }
}

// Falls back to synthesizing Cmd+C and reading the general pasteboard, then
// restores the user's previous clipboard contents.
char *booklex_copy_selected_text(void) {
    @autoreleasepool {
        NSPasteboard *pasteboard = [NSPasteboard generalPasteboard];
        NSArray *previousItems = [pasteboard pasteboardItems];
        NSMutableArray *savedItems = [NSMutableArray array];
        for (NSPasteboardItem *item in previousItems) {
            NSPasteboardItem *copy = [[NSPasteboardItem alloc] init];
            for (NSPasteboardType type in [item types]) {
                NSData *data = [item dataForType:type];
                if (data != nil) {
                    [copy setData:data forType:type];
                }
            }
            [savedItems addObject:copy];
            [copy release];
        }
        NSInteger previousChangeCount = pasteboard.changeCount;

        CGEventSourceRef source = CGEventSourceCreate(kCGEventSourceStateHIDSystemState);
        if (source == NULL) {
            return NULL;
        }
        // Virtual key code 8 is 'C' on the US layout; the Command flag makes
        // it Cmd+C regardless of keyboard layout.
        CGEventRef keyDown = CGEventCreateKeyboardEvent(source, (CGKeyCode)8, true);
        CGEventRef keyUp = CGEventCreateKeyboardEvent(source, (CGKeyCode)8, false);
        if (keyDown == NULL || keyUp == NULL) {
            if (keyDown != NULL) CFRelease(keyDown);
            if (keyUp != NULL) CFRelease(keyUp);
            CFRelease(source);
            return NULL;
        }
        CGEventSetFlags(keyDown, kCGEventFlagMaskCommand);
        CGEventSetFlags(keyUp, kCGEventFlagMaskCommand);
        CGEventPost(kCGHIDEventTap, keyDown);
        usleep(20000);
        CGEventPost(kCGHIDEventTap, keyUp);
        CFRelease(keyDown);
        CFRelease(keyUp);
        CFRelease(source);

        char *result = NULL;
        BOOL changed = NO;
        for (int i = 0; i < 30; i++) {
            usleep(10000);
            if (pasteboard.changeCount != previousChangeCount) {
                changed = YES;
                NSString *copied = [pasteboard stringForType:NSPasteboardTypeString];
                if (copied != nil) {
                    result = booklex_copy_utf8(copied);
                }
                break;
            }
        }

        if (changed) {
            [pasteboard clearContents];
            if ([savedItems count] > 0) {
                [pasteboard writeObjects:savedItems];
            }
        }
        return result;
    }
}

int booklex_ax_is_trusted(int prompt) {
    @autoreleasepool {
        if (!prompt) {
            return AXIsProcessTrusted() ? 1 : 0;
        }
        NSDictionary *options = @{(id)kAXTrustedCheckOptionPrompt: @YES};
        return AXIsProcessTrustedWithOptions((CFDictionaryRef)options) ? 1 : 0;
    }
}

void booklex_open_accessibility_settings(void) {
    @autoreleasepool {
        NSURL *url = [NSURL URLWithString:@"x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"];
        if (url != nil) {
            [[NSWorkspace sharedWorkspace] openURL:url];
        }
    }
}

int booklex_cursor_and_screen(double *cursorX, double *cursorY,
                              double *screenX, double *screenY,
                              double *screenW, double *screenH) {
    @autoreleasepool {
        CGEventRef event = CGEventCreate(NULL);
        if (event == NULL) {
            return 0;
        }
        CGPoint cursor = CGEventGetLocation(event);
        CFRelease(event);

        uint32_t displayCount = 0;
        if (CGGetActiveDisplayList(0, NULL, &displayCount) != kCGErrorSuccess || displayCount == 0) {
            return 0;
        }
        if (displayCount > 16) {
            displayCount = 16;
        }
        CGDirectDisplayID displays[16];
        if (CGGetActiveDisplayList(displayCount, displays, &displayCount) != kCGErrorSuccess) {
            return 0;
        }
        CGDirectDisplayID target = CGMainDisplayID();
        for (uint32_t i = 0; i < displayCount; i++) {
            CGRect bounds = CGDisplayBounds(displays[i]);
            if (cursor.x >= bounds.origin.x && cursor.x < bounds.origin.x + bounds.size.width &&
                cursor.y >= bounds.origin.y && cursor.y < bounds.origin.y + bounds.size.height) {
                target = displays[i];
                break;
            }
        }
        CGRect bounds = CGDisplayBounds(target);

        *cursorX = cursor.x;
        *cursorY = cursor.y;
        *screenX = bounds.origin.x;
        *screenY = bounds.origin.y;
        *screenW = bounds.size.width;
        *screenH = bounds.size.height;
        return 1;
    }
}

static BOOL booklexFrontmostIsSelf(void) {
    NSRunningApplication *frontmost = [[NSWorkspace sharedWorkspace] frontmostApplication];
    if (frontmost == nil) {
        return YES;
    }
    return [frontmost processIdentifier] == [[NSProcessInfo processInfo] processIdentifier];
}

int booklex_start_selection_monitor(void) {
    __block int installed = 0;
    void (^install)(void) = ^{
        @autoreleasepool {
            if (booklexMouseDownMonitor != nil && booklexMouseUpMonitor != nil) {
                installed = 1;
                return;
            }
            id downMonitor = [NSEvent addGlobalMonitorForEventsMatchingMask:NSEventMaskLeftMouseDown
                                                                    handler:^(NSEvent *event) {
                NSPoint point = [NSEvent mouseLocation];
                NSTimeInterval now = [NSDate timeIntervalSinceReferenceDate];
                double dx = point.x - booklexLastMouseDownPoint.x;
                double dy = point.y - booklexLastMouseDownPoint.y;
                if (now - booklexLastMouseDownTime <= 0.8 && (dx * dx + dy * dy) <= 25.0) {
                    booklexMouseClickCount += 1;
                } else {
                    booklexMouseClickCount = 1;
                }
                booklexLastMouseDownPoint = point;
                booklexLastMouseDownTime = now;
            }];
            id upMonitor = [NSEvent addGlobalMonitorForEventsMatchingMask:NSEventMaskLeftMouseUp
                                                                  handler:^(NSEvent *event) {
                if (booklexFrontmostIsSelf()) {
                    return;
                }
                NSPoint point = [NSEvent mouseLocation];
                double dx = point.x - booklexLastMouseDownPoint.x;
                double dy = point.y - booklexLastMouseDownPoint.y;
                BOOL dragged = (dx * dx + dy * dy) > 9.0;
                if (!dragged && booklexMouseClickCount != 2 && [event clickCount] != 2) {
                    return;
                }
                booklexSelectionMonitorCallback();
            }];
            if (downMonitor != nil && upMonitor != nil) {
                booklexMouseDownMonitor = [downMonitor retain];
                booklexMouseUpMonitor = [upMonitor retain];
                installed = 1;
            } else {
                if (downMonitor != nil) {
                    [NSEvent removeMonitor:downMonitor];
                }
                if (upMonitor != nil) {
                    [NSEvent removeMonitor:upMonitor];
                }
            }
        }
    };
    if ([NSThread isMainThread]) {
        install();
    } else {
        dispatch_sync(dispatch_get_main_queue(), install);
    }
    return installed;
}

void booklex_stop_selection_monitor(void) {
    void (^remove)(void) = ^{
        @autoreleasepool {
            if (booklexMouseDownMonitor != nil) {
                [NSEvent removeMonitor:booklexMouseDownMonitor];
                [booklexMouseDownMonitor release];
                booklexMouseDownMonitor = nil;
            }
            if (booklexMouseUpMonitor != nil) {
                [NSEvent removeMonitor:booklexMouseUpMonitor];
                [booklexMouseUpMonitor release];
                booklexMouseUpMonitor = nil;
            }
            booklexMouseClickCount = 0;
        }
    };
    if ([NSThread isMainThread]) {
        remove();
    } else {
        dispatch_sync(dispatch_get_main_queue(), remove);
    }
}
