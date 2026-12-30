use objc2_foundation::{NSNotificationCenter, NSNotificationName};
use objc2_ui_kit::{
    UIKeyboardDidChangeFrameNotification, UIKeyboardWillChangeFrameNotification,
    UIKeyboardWillHideNotification, UIKeyboardWillShowNotification,
};

use crate::ios::page::page_frame::PageFrame;

impl PageFrame {
    #[expect(unsafe_code, reason = "names the observer that WebKit registered")]
    pub fn make_room_alone(&self) {
        let Some(web) = self.page.view().subviews().firstObject() else {
            return;
        };
        let center = NSNotificationCenter::defaultCenter();
        for name in keyboard_moves() {
            // SAFETY: the observer is a live view, and the center only compares its address.
            unsafe { center.removeObserver_name_object(&web, Some(name), None) };
        }
    }
}

#[expect(unsafe_code, reason = "UIKit's notification names")]
fn keyboard_moves() -> impl Iterator<Item = &'static NSNotificationName> {
    // SAFETY: UIKit exports these names for the whole run.
    unsafe {
        [
            UIKeyboardWillShowNotification,
            UIKeyboardWillHideNotification,
            UIKeyboardWillChangeFrameNotification,
            UIKeyboardDidChangeFrameNotification,
        ]
    }
    .into_iter()
}

#[cfg(test)]
mod tests {
    use objc2::{MainThreadMarker, MainThreadOnly as _, sel};
    use objc2_core_foundation::CGRect;
    use objc2_ui_kit::UIView;

    use super::*;
    use crate::ios::page::test_support::parentless;
    use crate::ios::page::uikit_parent::UikitParent;

    #[expect(unsafe_code, reason = "observes UIKit's notifications as WebKit does")]
    fn hearing(
        parent: &UikitParent,
        main_thread: MainThreadMarker,
    ) -> PageFrame {
        let frame = PageFrame::within(parent, main_thread);
        let web = UIView::initWithFrame(UIView::alloc(main_thread), CGRect::ZERO);
        frame.page.view().addSubview(&web);
        let (center, leave) = (
            NSNotificationCenter::defaultCenter(),
            sel!(removeFromSuperview),
        );
        for name in keyboard_moves() {
            // SAFETY: the view has the selector, which takes nothing.
            unsafe { center.addObserver_selector_name_object(&web, leave, Some(name), None) };
        }
        frame
    }

    #[expect(unsafe_code, reason = "posts UIKit's notifications by hand")]
    fn tell(name: &NSNotificationName) {
        let center = NSNotificationCenter::defaultCenter();
        // SAFETY: the notification carries no object.
        unsafe { center.postNotificationName_object(name, None) };
    }

    #[test]
    fn a_page_no_longer_hears_the_keyboard_that_its_frame_makes_room_for() {
        let (parent, main_thread) = parentless();
        for name in keyboard_moves() {
            let (heard, deaf) = (hearing(&parent, main_thread), hearing(&parent, main_thread));
            deaf.make_room_alone();
            tell(name);
            let left = [heard, deaf].map(|frame| frame.page.view().subviews().len());
            assert_eq!(left, [0, 1], "{name}");
        }
    }
}
