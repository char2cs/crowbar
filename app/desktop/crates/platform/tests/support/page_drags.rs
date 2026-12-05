use objc2::rc::Retained;
use objc2::{MainThreadMarker, msg_send};
use objc2_app_kit::NSView;
use objc2_foundation::{NSArray, NSPoint, NSRect, NSSet, NSSize, NSString};
use objc2_web_kit::WKWebView;
use platform::PageClip;

use crate::appkit::{clipped, view_of_clip};

const FILES: &str = "NSFilenamesPboardType";

type Case<'a> = (&'a str, fn(&PageClip), &'a NSView);

pub(crate) fn a_hidden_page_takes_no_file_drag(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (_window, content, clip) = clipped(main_thread)?;
    let frame = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(200.0, 100.0));
    let page = web_page(main_thread, frame);
    let types = NSArray::from_retained_slice(&[NSString::from_str(FILES)]);
    content.registerForDraggedTypes(&types);
    view_of_clip(&content)?.addSubview(&page);
    let page: &NSView = &page;
    let cases: [Case<'_>; 2] = [
        ("a shown page", PageClip::show, page),
        ("a hidden page", PageClip::hide, &content),
    ];
    for (name, set, want) in cases {
        set(&clip);
        let found = drag_target(&content, NSPoint::new(20.0, 150.0));
        let taken = found
            .as_ref()
            .is_some_and(|found| std::ptr::eq(&raw const **found, want));
        taken
            .then_some(())
            .ok_or_else(|| format!("{name}: the drag goes to {found:?}"))?;
    }
    Ok(())
}

pub(crate) fn a_drop_is_read_at_its_point_on_the_page(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (_window, content, clip) = clipped(main_thread)?;
    clip.set_frame([40.0, 30.0, 200.0, 100.0]);
    let frame = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(200.0, 100.0));
    view_of_clip(&content)?.addSubview(&web_page(main_thread, frame));
    let (window_x, window_y) = (50.0, 200.0 - 30.0 - 20.0);
    let reported = (window_x, 100.0 - window_y);
    let read = clip.drop_points().page_point(reported);
    (read == (10.0, 20.0))
        .then_some(())
        .ok_or_else(|| format!("a drop at (10, 20) on the page reads as {read:?}"))
}

#[expect(
    unsafe_code,
    reason = "makes a WebKit page with its default configuration"
)]
fn web_page(
    main_thread: MainThreadMarker,
    frame: NSRect,
) -> Retained<WKWebView> {
    // SAFETY: `initWithFrame:` is a WKWebView initializer and takes a rectangle.
    unsafe { msg_send![main_thread.alloc::<WKWebView>(), initWithFrame: frame] }
}

#[expect(unsafe_code, reason = "asks AppKit which view a file drag would go to")]
fn drag_target(
    content: &NSView,
    mut at: NSPoint,
) -> Option<Retained<NSView>> {
    let types = NSSet::from_retained_slice(&[NSString::from_str(FILES)]);
    let at: *mut NSPoint = &raw mut at;
    // SAFETY: the drag hit test reads a point and a set of types and returns a view or nil.
    unsafe { msg_send![content, _hitTest: at, dragTypes: &*types] }
}
