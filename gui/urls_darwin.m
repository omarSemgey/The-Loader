#import <Cocoa/Cocoa.h>
#include "_cgo_export.h"

@interface LoaderURLHandler : NSObject
@end

@implementation LoaderURLHandler
- (void)handle:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply {
    NSString *url = [[event paramDescriptorForKeyword:keyDirectObject] stringValue];
    if (url) goOpenURL((char *)[url UTF8String]);
}
@end

void installURLHandler(void) {
    static LoaderURLHandler *handler;
    handler = [LoaderURLHandler new];
    [[NSAppleEventManager sharedAppleEventManager] setEventHandler:handler andSelector:@selector(handle:reply:) forEventClass:kInternetEventClass andEventID:kAEGetURL];
}