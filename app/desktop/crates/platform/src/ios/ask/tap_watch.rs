#![expect(unsafe_code, reason = "a target and delegate that UIKit calls")]

use objc2::rc::Retained;
use objc2::runtime::ProtocolObject;
use objc2::{DefinedClass as _, MainThreadOnly, define_class, msg_send, sel};
use objc2_foundation::{NSObject, NSObjectProtocol};
use objc2_ui_kit::{UIGestureRecognizer, UIGestureRecognizerDelegate, UITapGestureRecognizer};

use crate::intent::on_press::OnPress;
use crate::ios::page::page_frame::PageFrame;

define_class!(
    #[unsafe(super(NSObject))]
    #[thread_kind = MainThreadOnly]
    #[ivars = OnPress]
    #[derive(Debug)]
    pub(super) struct TapWatch;

    impl TapWatch {
        #[unsafe(method(tapped:))]
        fn tapped(&self, _tap: &UIGestureRecognizer) {
            self.ivars().press();
        }
    }

    // SAFETY: NSObjectProtocol has no requirements beyond NSObject's.
    unsafe impl NSObjectProtocol for TapWatch {}

    // SAFETY: the one method declared here has the protocol's signature.
    unsafe impl UIGestureRecognizerDelegate for TapWatch {
        #[unsafe(method(gestureRecognizer:shouldRecognizeSimultaneouslyWithGestureRecognizer:))]
        fn is_heard_beside(
            &self,
            _tap: &UIGestureRecognizer,
            _page_s_own: &UIGestureRecognizer,
        ) -> bool {
            true
        }
    }
);

impl TapWatch {
    pub(super) fn on(
        frame: &PageFrame,
        on_press: OnPress,
    ) -> Retained<Self> {
        let view = frame.page.view();
        let this = Self::alloc(frame.main_thread).set_ivars(on_press);
        // SAFETY: `init` is NSObject's designated initializer.
        let this: Retained<Self> = unsafe { msg_send![super(this), init] };
        // SAFETY: the target has the selector, which takes the recognizer.
        let tap = unsafe {
            UITapGestureRecognizer::initWithTarget_action(
                UITapGestureRecognizer::alloc(frame.main_thread),
                Some(&this),
                Some(sel!(tapped:)),
            )
        };
        tap.setCancelsTouchesInView(false);
        tap.setDelaysTouchesEnded(false);
        tap.setDelegate(Some(ProtocolObject::from_ref(&*this)));
        view.addGestureRecognizer(&tap);
        this
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use super::*;
    use crate::ios::page::test_support::parentless;

    #[test]
    fn a_tap_is_told_and_left_to_the_page() {
        let (parent, main_thread) = parentless();
        let frame = PageFrame::within(&parent, main_thread);
        let presses = Rc::new(Cell::new(0));
        let counted = Rc::clone(&presses);
        let watch = TapWatch::on(&frame, OnPress::new(move || counted.set(counted.get() + 1)));
        let taps = frame.page.view().gestureRecognizers().unwrap();
        let tap = taps.firstObject().unwrap();
        assert!(!tap.cancelsTouchesInView(), "the page hears it too");
        assert!(!tap.delaysTouchesEnded(), "and as soon");
        // SAFETY: the protocol's method, with two live recognizers.
        let beside: bool = unsafe {
            msg_send![&*watch, gestureRecognizer: &*tap, shouldRecognizeSimultaneouslyWithGestureRecognizer: &*tap]
        };
        assert!(beside, "and neither stops the other");
        // SAFETY: the watch has the selector, which takes the recognizer.
        let () = unsafe { msg_send![&*watch, tapped: &*tap] };
        assert_eq!(presses.get(), 1);
    }
}
