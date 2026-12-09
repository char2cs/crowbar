#[cfg(feature = "appkit-probe")]
use std::cell::RefCell;

#[cfg(feature = "appkit-probe")]
use objc2::rc::Retained;
use objc2::{DefinedClass as _, MainThreadMarker};
#[cfg(feature = "appkit-probe")]
use objc2::{MainThreadOnly, define_class, msg_send};
use objc2_app_kit::{NSApplication, NSEventType};
#[cfg(feature = "appkit-probe")]
use objc2_app_kit::{NSBackingStoreType, NSEvent, NSWindow, NSWindowStyleMask};
#[cfg(feature = "appkit-probe")]
use objc2_foundation::{NSPoint, NSRect};

use crate::macos::page_clip::{ClipView, PageClip};

const PRESSES: [NSEventType; 3] = [
    NSEventType::LeftMouseDown,
    NSEventType::RightMouseDown,
    NSEventType::OtherMouseDown,
];

impl ClipView {
    pub(super) fn report_a_press(&self) {
        let app = NSApplication::sharedApplication(MainThreadMarker::from(self));
        let Some(event) = app.currentEvent().filter(|event| is_press(event.r#type())) else {
            return;
        };
        let left = event.r#type() == NSEventType::LeftMouseDown;
        self.ivars().press.replace(left.then_some(event));
        if let Some(on_press) = &self.ivars().on_press {
            on_press.press();
        }
    }
}

impl PageClip {
    pub fn move_window(&self) {
        let press = self.0.ivars().press.take();
        if let (Some(window), Some(press)) = (self.0.window(), press) {
            window.performWindowDragWithEvent(&press);
        }
    }
}

#[cfg(feature = "appkit-probe")]
define_class!(
    // PLATFORM: macos a probe window keeps each press it is asked to be dragged by and stays put.
    #[unsafe(super(NSWindow))]
    #[thread_kind = MainThreadOnly]
    #[ivars = RefCell<Vec<(NSEventType, NSPoint)>>]
    pub struct DragProbe;

    impl DragProbe {
        #[unsafe(method(performWindowDragWithEvent:))]
        fn drag(&self, event: &NSEvent) {
            let dragged = (event.r#type(), event.locationInWindow());
            self.ivars().borrow_mut().push(dragged);
        }
    }
);

#[cfg(feature = "appkit-probe")]
impl DragProbe {
    #[expect(unsafe_code, reason = "calls NSWindow's designated initializer")]
    pub fn new(
        main_thread: MainThreadMarker,
        frame: NSRect,
    ) -> Retained<Self> {
        let this = Self::alloc(main_thread).set_ivars(RefCell::default());
        let style = NSWindowStyleMask::Titled;
        let backing = NSBackingStoreType::Buffered;
        // SAFETY: `initWithContentRect:styleMask:backing:defer:` is NSWindow's designated initializer.
        unsafe {
            msg_send![super(this), initWithContentRect: frame, styleMask: style, backing: backing, defer: true]
        }
    }

    pub fn dragged(&self) -> Vec<(NSEventType, NSPoint)> {
        self.ivars().borrow().clone()
    }
}

fn is_press(kind: NSEventType) -> bool {
    PRESSES.contains(&kind)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_button_going_down_is_a_press() {
        let cases = [
            (NSEventType::LeftMouseDown, true),
            (NSEventType::RightMouseDown, true),
            (NSEventType::OtherMouseDown, true),
            (NSEventType::LeftMouseUp, false),
            (NSEventType::MouseMoved, false),
            (NSEventType::LeftMouseDragged, false),
            (NSEventType::ScrollWheel, false),
            (NSEventType::KeyDown, false),
        ];
        for (kind, want) in cases {
            assert_eq!(is_press(kind), want, "{kind:?}");
        }
    }
}
