use objc2::{MainThreadMarker, MainThreadOnly as _};
use objc2_core_foundation::CGRect;
use objc2_ui_kit::UIView;

use crate::ios::page::uikit_parent::UikitParent;

#[expect(unsafe_code, reason = "makes a view in a test that has no main loop")]
pub(super) fn parentless() -> (UikitParent, MainThreadMarker) {
    // SAFETY: the test process never runs UIKit's main loop, so no other thread uses the view.
    let main_thread = unsafe { MainThreadMarker::new_unchecked() };
    let view = UIView::initWithFrame(UIView::alloc(main_thread), CGRect::ZERO);
    (UikitParent::of(view), main_thread)
}
