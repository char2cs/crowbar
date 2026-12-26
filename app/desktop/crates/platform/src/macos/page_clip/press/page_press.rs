#[cfg(feature = "appkit-probe")]
use std::cell::RefCell;

#[cfg(feature = "appkit-probe")]
use objc2::rc::Retained;
use objc2::runtime::{AnyClass, Imp, Sel};
use objc2::{DefinedClass as _, MainThreadMarker, msg_send, sel};
#[cfg(feature = "appkit-probe")]
use objc2::{MainThreadOnly, define_class};
use objc2_app_kit::{NSApplication, NSEvent, NSEventType, NSView};
#[cfg(feature = "appkit-probe")]
use objc2_app_kit::{NSBackingStoreType, NSWindow, NSWindowStyleMask};
#[cfg(feature = "appkit-probe")]
use objc2_foundation::{NSPoint, NSRect};

use crate::macos::page_clip::{ClipView, PageClip};
use crate::macos::runtime::replace;

const RETURN_KEY: u16 = 36;
const SPACE_KEY: u16 = 49;
const ENTER_KEY: u16 = 76;

const PRESSES: [NSEventType; 3] = [
    NSEventType::LeftMouseDown,
    NSEventType::RightMouseDown,
    NSEventType::OtherMouseDown,
];

impl ClipView {
    pub(crate) fn report_a_press(&self) {
        let app = NSApplication::sharedApplication(MainThreadMarker::from(self));
        let Some(event) = app.currentEvent().filter(|event| is_press(event.r#type())) else {
            return;
        };
        let left = event.r#type() == NSEventType::LeftMouseDown;
        self.ivars().press.replace(left.then_some(event));
        self.pressed();
    }

    fn pressed(&self) {
        if let Some(on_press) = &self.ivars().on_press {
            on_press.press();
        }
    }
}

impl PageClip {
    pub fn report_keys(&self) {
        for page in self.0.subviews().to_vec() {
            report_keys_of(&page);
        }
    }

    pub fn move_window(&self) {
        let press = self.0.ivars().press.take();
        if let (Some(window), Some(press)) = (self.0.window(), press) {
            window.performWindowDragWithEvent(&press);
        }
    }
}

#[expect(unsafe_code, reason = "swaps the key method of the page's class")]
fn report_keys_of(page: &NSView) {
    // SAFETY: `class` returns the view's class, which lives for the process.
    let class: &AnyClass = unsafe { msg_send![page, class] };
    let with = press_on_activation as *const ();
    // SAFETY: both are function pointers; the runtime calls it with its method's signature.
    let with = unsafe { std::mem::transmute::<*const (), Imp>(with) };
    replace(class, (sel!(keyDown:), sel!(crowbarPageKeyDown:)), with);
}

#[expect(
    unsafe_code,
    reason = "reads the superview and calls the replaced method"
)]
extern "C-unwind" fn press_on_activation(
    page: &NSView,
    _selector: Sel,
    event: &NSEvent,
) {
    // SAFETY: the superview is read on the main thread, which owns the tree.
    let above = unsafe { page.superview() };
    let clip = above.and_then(|above| above.downcast::<ClipView>().ok());
    if let Some(clip) = clip.filter(|_| activates(event.keyCode())) {
        clip.pressed();
    }
    // SAFETY: the kept method is the original, with the same signature.
    let (): () = unsafe { msg_send![page, crowbarPageKeyDown: event] };
}

fn activates(key: u16) -> bool {
    [RETURN_KEY, ENTER_KEY, SPACE_KEY].contains(&key)
}

#[cfg(feature = "appkit-probe")]
define_class!(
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
