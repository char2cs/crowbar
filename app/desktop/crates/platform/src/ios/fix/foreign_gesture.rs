use objc2::runtime::{AnyClass, AnyObject, Bool, Sel};
use objc2::{msg_send, sel};
use objc2_ui_kit::{UIGestureRecognizer, UIScreenEdgePanGestureRecognizer};

use crate::macos::runtime::{replace, untyped};

pub fn allow_foreign_gestures() {
    let Some(drawn) = drawn() else {
        return;
    };
    let names = (
        sel!(gestureRecognizerShouldBegin:),
        sel!(crowbarGestureRecognizerShouldBegin:),
    );
    let with: extern "C-unwind" fn(_, _, _) -> _ = should_begin;
    replace(drawn, names, untyped(with as *const ()));
}

#[must_use]
pub fn finds_gestures() -> bool {
    drawn().is_some()
}

fn drawn() -> Option<&'static AnyClass> {
    AnyClass::get(c"GPUIMetalView").filter(|class| {
        class
            .instance_method(sel!(gestureRecognizerShouldBegin:))
            .is_some()
    })
}

#[expect(unsafe_code, reason = "calls the method this one replaced")]
extern "C-unwind" fn should_begin(
    view: &AnyObject,
    _: Sel,
    gesture: &UIGestureRecognizer,
) -> Bool {
    if gesture
        .downcast_ref::<UIScreenEdgePanGestureRecognizer>()
        .is_none()
    {
        return Bool::YES;
    }
    // SAFETY: the kept method is the original, with the same signature.
    unsafe { msg_send![view, crowbarGestureRecognizerShouldBegin: gesture] }
}

#[cfg(test)]
mod tests {
    use objc2::rc::Retained;
    use objc2::runtime::{ClassBuilder, NSObject};
    use objc2::{ClassType as _, MainThreadMarker};
    use objc2_ui_kit::UIPanGestureRecognizer;

    use super::*;

    extern "C-unwind" fn refuse(
        _: &AnyObject,
        _: Sel,
        _: &UIGestureRecognizer,
    ) -> Bool {
        Bool::NO
    }

    #[expect(unsafe_code, reason = "declares the class GPUI draws in")]
    fn declare() -> &'static AnyClass {
        let mut builder = ClassBuilder::new(c"GPUIMetalView", NSObject::class()).unwrap();
        let method: extern "C-unwind" fn(_, _, _) -> _ = refuse;
        // SAFETY: the function's signature is the selector's.
        unsafe { builder.add_method(sel!(gestureRecognizerShouldBegin:), method) };
        builder.register()
    }

    #[test]
    #[expect(unsafe_code, reason = "messages the class just declared")]
    fn a_gesture_that_is_not_gpui_s_own_may_begin() {
        assert!(!finds_gestures(), "nothing draws yet");
        let class = declare();
        assert!(finds_gestures());
        allow_foreign_gestures();
        // SAFETY: the test process never runs UIKit's main loop, so no other thread uses it.
        let main_thread = unsafe { MainThreadMarker::new_unchecked() };
        // SAFETY: `new` returns an instance of the class just registered.
        let view: Retained<NSObject> = unsafe { msg_send![class, new] };
        let pan = UIPanGestureRecognizer::new(main_thread);
        let edge = UIScreenEdgePanGestureRecognizer::new(main_thread);
        // SAFETY: the selector takes a recognizer and answers whether it may begin.
        let foreign: bool = unsafe { msg_send![&view, gestureRecognizerShouldBegin: &*pan] };
        // SAFETY: the selector takes a recognizer and answers whether it may begin.
        let own: bool = unsafe { msg_send![&view, gestureRecognizerShouldBegin: &*edge] };
        assert_eq!((foreign, own), (true, false));
    }
}
