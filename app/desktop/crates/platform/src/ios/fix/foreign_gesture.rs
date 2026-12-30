use objc2::runtime::{AnyClass, AnyObject, Bool, Sel};
use objc2::{ClassType as _, msg_send, sel};
use objc2_ui_kit::{UIGestureRecognizer, UIScreenEdgePanGestureRecognizer, UIView};

use crate::ios::page::uikit_parent::UikitParent;
use crate::macos::runtime::{replace, untyped};

pub fn allow_foreign_gestures(parent: &UikitParent) {
    let Some(drawn) = drawn(parent) else {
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
pub fn finds_gestures(parent: &UikitParent) -> bool {
    drawn(parent).is_some()
}

fn drawn(parent: &UikitParent) -> Option<&'static AnyClass> {
    let view: &AnyObject = parent.view();
    let class = view.class();
    let own = class.instance_method(sel!(gestureRecognizerShouldBegin:));
    let inherited = UIView::class().instance_method(sel!(gestureRecognizerShouldBegin:));
    (own != inherited).then_some(class)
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
    use objc2::MainThreadMarker;
    use objc2::rc::{Allocated, Retained};
    use objc2::runtime::ClassBuilder;
    use objc2_ui_kit::UIPanGestureRecognizer;

    use super::*;
    use crate::ios::page::test_support::parentless;

    extern "C-unwind" fn refuse(
        _: &AnyObject,
        _: Sel,
        _: &UIGestureRecognizer,
    ) -> Bool {
        Bool::NO
    }

    #[expect(unsafe_code, reason = "declares a class that draws as GPUI's does")]
    fn drawing(_: MainThreadMarker) -> UikitParent {
        let mut builder = ClassBuilder::new(c"RefusingView", UIView::class()).unwrap();
        let method: extern "C-unwind" fn(_, _, _) -> _ = refuse;
        // SAFETY: the function's signature is the selector's.
        unsafe { builder.add_method(sel!(gestureRecognizerShouldBegin:), method) };
        let class = builder.register();
        // SAFETY: the class just registered is a `UIView`.
        let view: Allocated<UIView> = unsafe { msg_send![class, alloc] };
        // SAFETY: `init` of an allocated view returns that view.
        let view: Retained<UIView> = unsafe { msg_send![view, init] };
        UikitParent::of(view)
    }

    #[test]
    #[expect(unsafe_code, reason = "messages the view just made")]
    fn the_window_s_own_view_lets_a_foreign_gesture_begin() {
        let (plain, main_thread) = parentless();
        assert!(!finds_gestures(&plain), "a plain view refuses nothing");
        let parent = drawing(main_thread);
        assert!(finds_gestures(&parent));
        allow_foreign_gestures(&parent);
        let pan = UIPanGestureRecognizer::new(main_thread);
        let edge = UIScreenEdgePanGestureRecognizer::new(main_thread);
        let view = parent.view();
        // SAFETY: the selector takes a recognizer and answers whether it may begin.
        let foreign: bool = unsafe { msg_send![view, gestureRecognizerShouldBegin: &*pan] };
        // SAFETY: the selector takes a recognizer and answers whether it may begin.
        let own: bool = unsafe { msg_send![view, gestureRecognizerShouldBegin: &*edge] };
        assert_eq!((foreign, own), (true, false));
    }
}
