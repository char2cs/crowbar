use std::ffi::c_void;
use std::ptr::NonNull;

use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{NSApplication, NSView, NSWindow};
use raw_window_handle::{
    AppKitWindowHandle, HandleError, HasWindowHandle, RawWindowHandle, WindowHandle,
};

use crate::macos::apple::first_in_tree;

#[derive(Debug, Clone)]
pub struct AppkitParent(Retained<NSView>);

impl AppkitParent {
    pub fn find(
        address: usize,
        main_thread: MainThreadMarker,
    ) -> Option<Self> {
        NSApplication::sharedApplication(main_thread)
            .windows()
            .to_vec()
            .into_iter()
            .filter_map(|window| window.contentView())
            .find_map(|content| view_at(content, address))
            .map(Self)
    }

    pub(crate) fn view(&self) -> &NSView {
        &self.0
    }

    #[must_use]
    pub fn window(&self) -> Option<Retained<NSWindow>> {
        self.0.window()
    }
}

fn view_at(
    view: Retained<NSView>,
    address: usize,
) -> Option<Retained<NSView>> {
    first_in_tree(
        view,
        &|view: &Retained<NSView>| Retained::as_ptr(view).addr() == address,
        &|view: &Retained<NSView>| view.subviews().to_vec(),
    )
}

impl HasWindowHandle for AppkitParent {
    #[expect(
        unsafe_code,
        reason = "WindowHandle::borrow_raw is unsafe; the parent holds the view alive"
    )]
    fn window_handle(&self) -> Result<WindowHandle<'_>, HandleError> {
        let view = NonNull::from(&*self.0).cast::<c_void>();
        let handle = RawWindowHandle::AppKit(AppKitWindowHandle::new(view));
        // SAFETY: `self` holds a strong reference to the view for as long as the handle borrows it.
        Ok(unsafe { WindowHandle::borrow_raw(handle) })
    }
}

#[cfg(test)]
mod tests {
    use objc2::MainThreadOnly as _;
    use objc2_foundation::NSRect;

    use super::*;

    #[test]
    #[expect(unsafe_code, reason = "makes views in a test that has no main loop")]
    fn a_view_is_found_at_its_own_address_only() {
        // SAFETY: the test process never runs the main loop, so no other thread uses the views.
        let main_thread = unsafe { MainThreadMarker::new_unchecked() };
        let view = || NSView::initWithFrame(NSView::alloc(main_thread), NSRect::ZERO);
        let (window, page, other) = (view(), view(), view());
        window.addSubview(&page);
        let cases = [(&window, true), (&page, true), (&other, false)];
        for (asked, there) in cases {
            let address = Retained::as_ptr(asked).addr();
            assert_eq!(view_at(window.clone(), address).is_some(), there);
        }
    }
}
