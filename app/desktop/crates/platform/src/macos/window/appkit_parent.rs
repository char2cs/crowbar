use std::ffi::c_void;
use std::ptr::NonNull;

use block2::RcBlock;
use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{NSApplication, NSView, NSWindow};
use objc2_foundation::NSRunLoop;
use raw_window_handle::{
    AppKitWindowHandle, HandleError, HasWindowHandle, RawWindowHandle, WindowHandle,
};

use crate::macos::runtime::first_in_tree;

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

#[expect(unsafe_code, reason = "performBlock is unsafe in objc2")]
pub fn on_next_turn(
    _on_main: MainThreadMarker,
    task: impl Fn() + 'static,
) {
    let block = RcBlock::new(task);
    // SAFETY: the marker proves the main thread queues on its own run loop, so nothing crosses threads.
    unsafe {
        NSRunLoop::mainRunLoop().performBlock(&block);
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
    use std::cell::Cell;
    use std::rc::Rc;

    use super::*;

    #[test]
    #[expect(unsafe_code, reason = "queues from a test, which is no main thread")]
    fn a_task_never_runs_in_the_turn_that_asked_for_it() {
        let ran = Rc::new(Cell::new(false));
        let seen = Rc::clone(&ran);
        // SAFETY: the test process never runs the main loop, so the task stays with this thread.
        let main_thread = unsafe { MainThreadMarker::new_unchecked() };
        on_next_turn(main_thread, move || seen.set(true));
        assert!(!ran.get());
    }
}
