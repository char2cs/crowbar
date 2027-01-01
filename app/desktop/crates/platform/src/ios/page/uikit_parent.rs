use std::ffi::c_void;
use std::ptr::NonNull;

use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_ui_kit::{UIApplication, UIView, UIWindowScene};
use raw_window_handle::{
    HandleError, HasWindowHandle, RawWindowHandle, UiKitWindowHandle, WindowHandle,
};

use crate::macos::apple::first_in_tree;

#[derive(Debug, Clone)]
pub struct UikitParent(Retained<UIView>);

impl UikitParent {
    #[must_use]
    pub fn find(
        address: usize,
        main_thread: MainThreadMarker,
    ) -> Option<Self> {
        windows(main_thread)
            .find_map(|window| view_at(window, address))
            .map(Self)
    }

    pub(crate) fn of(view: Retained<UIView>) -> Self {
        Self(view)
    }

    pub(crate) fn view(&self) -> &UIView {
        &self.0
    }
}

fn view_at(
    view: Retained<UIView>,
    address: usize,
) -> Option<Retained<UIView>> {
    first_in_tree(
        view,
        &|view: &Retained<UIView>| Retained::as_ptr(view).addr() == address,
        &|view: &Retained<UIView>| view.subviews().to_vec(),
    )
}

pub(crate) fn windows(main_thread: MainThreadMarker) -> impl Iterator<Item = Retained<UIView>> {
    let windows = scenes(main_thread)
        .into_iter()
        .flat_map(|scene| scene.windows().to_vec());
    windows.map(Retained::into_super)
}

fn scenes(main_thread: MainThreadMarker) -> Vec<Retained<UIWindowScene>> {
    UIApplication::sharedApplication(main_thread)
        .connectedScenes()
        .iter()
        .filter_map(|scene| scene.downcast::<UIWindowScene>().ok())
        .collect()
}

#[expect(
    clippy::cast_precision_loss,
    reason = "no screen shows more frames a second than an f32 counts"
)]
pub(crate) fn frames_a_second(main_thread: MainThreadMarker) -> Option<f32> {
    let scene = scenes(main_thread).into_iter().next()?;
    Some(scene.screen().maximumFramesPerSecond() as f32)
}

impl HasWindowHandle for UikitParent {
    #[expect(
        unsafe_code,
        reason = "WindowHandle::borrow_raw is unsafe; the parent holds the view alive"
    )]
    fn window_handle(&self) -> Result<WindowHandle<'_>, HandleError> {
        let view = NonNull::from(&*self.0).cast::<c_void>();
        let handle = RawWindowHandle::UiKit(UiKitWindowHandle::new(view));
        // SAFETY: `self` holds a strong reference to the view for as long as the handle borrows it.
        Ok(unsafe { WindowHandle::borrow_raw(handle) })
    }
}

#[cfg(test)]
mod tests {
    use objc2::Message as _;

    use super::*;
    use crate::ios::page::test_support::parentless;

    #[test]
    fn a_view_is_found_below_the_one_it_lies_in() {
        let (parent, _) = parentless();
        let (child, _) = parentless();
        parent.view().addSubview(child.view());
        let address = std::ptr::from_ref(child.view()).addr();
        let found = view_at(parent.view().retain(), address).unwrap();
        assert_eq!(Retained::as_ptr(&found).addr(), address);
        assert!(view_at(child.view().retain(), 1).is_none());
    }
}
