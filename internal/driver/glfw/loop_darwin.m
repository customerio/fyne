//go:build darwin && !wasm && !test_web_driver

#import <AppKit/AppKit.h>

void postCocoaEmptyEvent(void) {
    @autoreleasepool {
        if (NSApp == nil) {
            return;
        }
        NSEvent *event = [NSEvent otherEventWithType:NSEventTypeApplicationDefined
                                            location:NSMakePoint(0, 0)
                                       modifierFlags:0
                                           timestamp:0
                                        windowNumber:0
                                             context:nil
                                             subtype:0
                                               data1:0
                                               data2:0];
        if (event != nil) {
            [NSApp postEvent:event atStart:YES];
        }
    }
}
