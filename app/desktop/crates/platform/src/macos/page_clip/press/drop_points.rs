use dispatch2::MainThreadBound;
use objc2::MainThreadMarker;
#[cfg(feature = "appkit-probe")]
use objc2::msg_send;
#[cfg(feature = "appkit-probe")]
use objc2::rc::Retained;
use objc2::rc::Weak;
#[cfg(feature = "appkit-probe")]
use objc2_app_kit::NSView;
use objc2_core_foundation::CGPoint;
#[cfg(feature = "appkit-probe")]
use objc2_foundation::{NSPoint, NSRect, NSSet, NSString};
#[cfg(feature = "appkit-probe")]
use objc2_web_kit::WKWebView;

use crate::macos::page_clip::{ClipView, PageClip};

#[derive(Debug)]
pub struct DropPoints(MainThreadBound<Weak<ClipView>>);

impl PageClip {
    pub fn drop_points(&self) -> DropPoints {
        let main_thread = MainThreadMarker::from(&*self.0);
        DropPoints(MainThreadBound::new(
            Weak::from_retained(&self.0),
            main_thread,
        ))
    }
}

impl DropPoints {
    pub fn page_point(
        &self,
        (x, y): (f64, f64),
    ) -> (f64, f64) {
        let clip = MainThreadMarker::new().and_then(|main_thread| self.0.get(main_thread).load());
        let Some(page) = clip.and_then(|clip| clip.subviews().firstObject()) else {
            return (x, y);
        };
        let height = page.frame().size.height;
        let (x, y) = flip(height, (x, y));
        let local = page.convertPoint_fromView(CGPoint::new(x, y), None);
        if page.isFlipped() {
            return (local.x, local.y);
        }
        flip(height, (local.x, local.y))
    }
}

fn flip(
    height: f64,
    (x, y): (f64, f64),
) -> (f64, f64) {
    (x, height - y)
}

#[cfg(feature = "appkit-probe")]
#[expect(
    unsafe_code,
    reason = "makes a WebKit page with its default configuration"
)]
pub fn web_page(
    main_thread: MainThreadMarker,
    frame: NSRect,
) -> Retained<WKWebView> {
    // SAFETY: `initWithFrame:` is a WKWebView initializer and takes a rectangle.
    unsafe { msg_send![main_thread.alloc::<WKWebView>(), initWithFrame: frame] }
}

#[cfg(feature = "appkit-probe")]
#[expect(unsafe_code, reason = "asks AppKit which view a file drag would go to")]
pub fn file_drag_target(
    content: &NSView,
    mut at: NSPoint,
    kind: &str,
) -> Option<Retained<NSView>> {
    let types = NSSet::from_retained_slice(&[NSString::from_str(kind)]);
    let at: *mut NSPoint = &raw mut at;
    // SAFETY: the drag hit test reads a point and a set of types and returns a view or nil.
    unsafe { msg_send![content, _hitTest: at, dragTypes: &*types] }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_point_is_counted_from_the_other_edge_of_the_page_and_back() {
        let cases = [
            ((10.0, 30.0), (10.0, 70.0), "a drop near the top"),
            ((5.0, 0.0), (5.0, 100.0), "the top edge"),
            ((0.0, 100.0), (0.0, 0.0), "the bottom edge"),
        ];
        for (reported, want, why) in cases {
            assert_eq!(flip(100.0, reported), want, "{why}");
            assert_eq!(flip(100.0, want), reported, "{why} back");
        }
    }
}
