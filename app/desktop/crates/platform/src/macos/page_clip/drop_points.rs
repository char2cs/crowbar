use dispatch2::MainThreadBound;
use objc2::MainThreadMarker;
use objc2::rc::Weak;
use objc2_core_foundation::CGPoint;

use crate::macos::page_clip::{ClipView, PageClip};

#[derive(Debug)]
pub struct DropPoints(MainThreadBound<Weak<ClipView>>);

impl DropPoints {
    pub(crate) fn of(clip: &PageClip) -> Self {
        let main_thread = MainThreadMarker::from(&*clip.0);
        Self(MainThreadBound::new(
            Weak::from_retained(&clip.0),
            main_thread,
        ))
    }

    // PLATFORM: macos wry reports a drop at the window's x and at the page's height less the window's y.
    pub fn page_point(
        &self,
        (x, y): (f64, f64),
    ) -> (f64, f64) {
        let clip = MainThreadMarker::new().and_then(|main_thread| self.0.get(main_thread).load());
        let Some(page) = clip.and_then(|clip| clip.subviews().firstObject()) else {
            return (x, y);
        };
        let height = page.frame().size.height;
        let local = page.convertPoint_fromView(CGPoint::new(x, height - y), None);
        let top = if page.isFlipped() {
            local.y
        } else {
            height - local.y
        };
        (local.x, top)
    }
}
