//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// fixBarIconSize undoes the 16x16 points that systray forces on every icon,
// so a wide image is not squeezed into a square.
static void fixBarIconSize(double w, double h) {
	dispatch_async(dispatch_get_main_queue(), ^{
		@try {
			NSStatusItem *item = [(NSObject *)[NSApp delegate] valueForKey:@"statusItem"];
			NSImage *img = item.button.image;
			if (img == nil) return;
			[img setSize:NSMakeSize(w, h)];
			item.button.image = nil; // re-assign so the status item recomputes its width
			item.button.image = img;
		} @catch (NSException *e) {
			// systray renamed its ivar: keep its 16x16 icon rather than crash
		}
	});
}
*/
import "C"

import (
	"bytes"
	"image/png"

	"fyne.io/systray"
)

// setBarIcon shows the PNG as a template icon at its real size. The PNG is drawn at 2x.
func setBarIcon(img []byte) error {
	cfg, err := png.DecodeConfig(bytes.NewReader(img))
	if err != nil {
		return err
	}
	systray.SetTemplateIcon(img, img) // template: macOS tints it for light and dark bars
	C.fixBarIconSize(C.double(cfg.Width)/2, C.double(cfg.Height)/2)
	return nil
}
