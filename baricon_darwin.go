//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
#import <Cocoa/Cocoa.h>

static const CGFloat kLogo = 16, kGapInner = 4, kGapOuter = 10; // points

// setBar draws "logo text  logo text" with the menu bar font, so it matches the other
// status items and stays sharp at any display scale. The data is copied before it returns.
static void setBar(const void *logo0, int len0, const char *text0, const void *logo1, int len1, const char *text1) {
	NSArray<NSImage *> *logos = @[
		[[NSImage alloc] initWithData:[NSData dataWithBytes:logo0 length:len0]],
		[[NSImage alloc] initWithData:[NSData dataWithBytes:logo1 length:len1]],
	];
	NSArray<NSString *> *texts = @[@(text0), @(text1)];
	dispatch_async(dispatch_get_main_queue(), ^{
		NSStatusItem *item;
		@try {
			item = [(NSObject *)[NSApp delegate] valueForKey:@"statusItem"];
		} @catch (NSException *e) {
			return; // systray renamed its ivar: show nothing rather than crash
		}
		// monospaced digits: the widget does not change width when a number changes
		NSFont *font = [NSFont monospacedDigitSystemFontOfSize:[NSFont menuBarFontOfSize:0].pointSize weight:NSFontWeightRegular];
		NSDictionary *attrs = @{NSFontAttributeName: font, NSForegroundColorAttributeName: NSColor.blackColor};
		CGFloat h = NSStatusBar.systemStatusBar.thickness, w = 0;
		for (NSString *t in texts) {
			w += (w ? kGapOuter : 0) + kLogo + kGapInner + ceil([t sizeWithAttributes:attrs].width);
		}
		NSImage *img = [NSImage imageWithSize:NSMakeSize(w, h) flipped:NO drawingHandler:^BOOL(NSRect r) {
			CGFloat x = 0, baseline = round((h - font.capHeight) / 2);
			for (NSUInteger i = 0; i < texts.count; i++) {
				[logos[i] drawInRect:NSMakeRect(x, round((h - kLogo) / 2), kLogo, kLogo)];
				x += kLogo + kGapInner;
				// without NSStringDrawingUsesLineFragmentOrigin the rect origin is the baseline
				[texts[i] drawWithRect:NSMakeRect(x, baseline, w, 0) options:0 attributes:attrs];
				x += ceil([texts[i] sizeWithAttributes:attrs].width) + kGapOuter;
			}
			return YES;
		}];
		img.template = YES; // macOS tints it for light and dark bars
		item.button.image = img;
	});
}
*/
import "C"

import (
	_ "embed"
	"unsafe"
)

var (
	//go:embed assets/claude.png
	claudeLogo []byte
	//go:embed assets/openai.png
	openaiLogo []byte
)

// showBar shows the Claude and OpenAI logos, each followed by the plan usage of its app.
func showBar(u Usage) {
	claude, codex := C.CString(planLabel(u.For("Claude"))), C.CString(planLabel(u.For("Codex")))
	defer C.free(unsafe.Pointer(claude))
	defer C.free(unsafe.Pointer(codex))
	C.setBar(unsafe.Pointer(&claudeLogo[0]), C.int(len(claudeLogo)), claude,
		unsafe.Pointer(&openaiLogo[0]), C.int(len(openaiLogo)), codex)
}
