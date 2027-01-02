use std::cell::{Cell, RefCell};
use std::ffi::c_void;
use std::ptr::NonNull;

use objc2::rc::Retained;
use objc2::{DefinedClass as _, MainThreadOnly, define_class, msg_send};
use objc2_app_kit::{NSAppearanceCustomization as _, NSView};
use objc2_core_foundation::{CGPoint, CGRect, CGSize};
use raw_window_handle::{
    AppKitWindowHandle, HandleError, HasWindowHandle, RawWindowHandle, WindowHandle,
};

pub(crate) mod keys;
pub(crate) mod picture;
pub(crate) mod press;

use crate::error::Error;
use crate::macos::corners::CORNERS;
use crate::macos::page_clip::picture::clip_state::ClipState;
use crate::macos::window::appkit_parent::AppkitParent;
use crate::macos::window::frost::Frost;
pub use press::drop_points::DropPoints;
#[cfg(feature = "appkit-probe")]
pub use press::drop_points::{file_drag_target, web_page};
pub use press::on_press::OnPress;
#[cfg(feature = "appkit-probe")]
pub use press::page_press::DragProbe;
#[cfg(feature = "appkit-probe")]
pub use press::swallowing_holder::SwallowingHolder;

define_class!(
    #[unsafe(super(NSView))]
    #[thread_kind = MainThreadOnly]
    #[ivars = ClipState]
    #[derive(Debug)]
    struct ClipView;

    impl ClipView {
        #[unsafe(method(isFlipped))]
        fn flipped(&self) -> bool {
            true
        }

        #[unsafe(method_id(hitTest:))]
        fn hit(&self, point: CGPoint) -> Option<Retained<NSView>> {
            self.taking(point)
        }
    }
);

impl ClipView {
    #[expect(unsafe_code, reason = "calls NSView's own hit test")]
    fn taking(
        &self,
        point: CGPoint,
    ) -> Option<Retained<NSView>> {
        // SAFETY: the superview is read on the main thread, which owns the tree.
        let above = unsafe { self.superview() };
        let local = self.convertPoint_fromView(point, above.as_deref());
        if self.ivars().shape.get().cuts(local) {
            return None;
        }
        // SAFETY: `hitTest:` of the superclass takes a point and returns a view or nil.
        let hit: Option<Retained<NSView>> = unsafe { msg_send![super(self), hitTest: point] };
        let own: &NSView = self;
        let page =
            hit.filter(|view| !std::ptr::eq(Retained::as_ptr(view), std::ptr::from_ref(own)));
        if page.is_some() {
            self.report_a_press();
        }
        page
    }
}

#[derive(Debug)]
pub struct PageClip(Retained<ClipView>);

impl PageClip {
    #[expect(unsafe_code, reason = "calls NSView's designated initializer")]
    pub fn within(
        parent: &AppkitParent,
        on_press: Option<OnPress>,
    ) -> Result<Self, Error> {
        let main_thread = objc2::MainThreadMarker::new().ok_or(Error::Clip)?;
        let state = ClipState {
            shape: Cell::default(),
            on_press,
            press: RefCell::default(),
        };
        let this = ClipView::alloc(main_thread).set_ivars(state);
        // SAFETY: `initWithFrame:` is NSView's designated initializer and takes a rectangle.
        let view: Retained<ClipView> =
            unsafe { msg_send![super(this), initWithFrame: CGRect::ZERO] };
        view.setWantsLayer(true);
        view.setClipsToBounds(true);
        let clip = Self(view);
        clip.move_into(parent);
        Ok(clip)
    }

    #[expect(unsafe_code, reason = "reads the superview")]
    pub fn set_frame(
        &self,
        frame: [f64; CORNERS],
    ) {
        let [x, y, width, height] = frame;
        // SAFETY: the superview is read on the main thread, which owns the tree.
        let Some(parent) = (unsafe { self.0.superview() }) else {
            return;
        };
        let mut frame = CGRect::new(CGPoint::new(x, y), CGSize::new(width, height));
        if !parent.isFlipped() {
            frame.origin.y = from_bottom(parent.bounds().size.height, frame);
        }
        if self.0.frame() != frame {
            self.0.setFrame(frame);
            self.mask();
        }
    }

    pub fn show(&self) {
        self.0.setHidden(false);
    }

    pub fn hide(&self) {
        self.0.setHidden(true);
    }

    pub fn set_opacity(
        &self,
        opacity: f32,
    ) {
        self.0.setAlphaValue(f64::from(opacity));
    }

    pub fn wear(
        &self,
        tone: Frost,
    ) {
        self.0.setAppearance(tone.named().as_deref());
    }
}

fn from_bottom(
    height: f64,
    frame: CGRect,
) -> f64 {
    height - frame.origin.y - frame.size.height
}

impl Drop for PageClip {
    fn drop(&mut self) {
        self.0.removeFromSuperview();
    }
}

impl HasWindowHandle for PageClip {
    #[expect(
        unsafe_code,
        reason = "WindowHandle::borrow_raw is unsafe; the clip holds the view alive"
    )]
    fn window_handle(&self) -> Result<WindowHandle<'_>, HandleError> {
        let view = NonNull::from(&**self.0).cast::<c_void>();
        let handle = RawWindowHandle::AppKit(AppKitWindowHandle::new(view));
        // SAFETY: `self` holds a strong reference to the view for as long as the handle borrows it.
        Ok(unsafe { WindowHandle::borrow_raw(handle) })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_frame_is_counted_from_the_bottom_of_a_parent_that_is_not_flipped() {
        let frame = CGRect::new(CGPoint::new(0.0, 10.0), CGSize::new(5.0, 20.0));
        let y = from_bottom(100.0, frame);
        assert!((y - 70.0).abs() < f64::EPSILON, "{y}");
    }
}
