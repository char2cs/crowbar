use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{
    NSApplication, NSEvent, NSEventMask, NSEventModifierFlags, NSEventType, NSView,
};
use objc2_foundation::{NSDate, NSPoint, NSRect, NSSize, ns_string};
use platform::{AppkitParent, DragProbe, PageClip};

const PRESS: NSPoint = NSPoint::new(20.0, 170.0);
const BESIDE: NSPoint = NSPoint::new(250.0, 170.0);

fn made_current(
    main_thread: MainThreadMarker,
    (kind, at): (NSEventType, NSPoint),
) -> Result<(), String> {
    let event = NSEvent::mouseEventWithType_location_modifierFlags_timestamp_windowNumber_context_eventNumber_clickCount_pressure(
        kind,
        at,
        NSEventModifierFlags::empty(),
        0.0,
        0,
        None,
        0,
        1,
        1.0,
    )
    .ok_or("no mouse event")?;
    let app = NSApplication::sharedApplication(main_thread);
    app.postEvent_atStart(&event, true);
    let deadline = NSDate::dateWithTimeIntervalSinceNow(5.0);
    let mode = ns_string!("kCFRunLoopDefaultMode");
    app.nextEventMatchingMask_untilDate_inMode_dequeue(
        NSEventMask::Any,
        Some(&deadline),
        mode,
        true,
    )
    .filter(|current| current.r#type() == kind)
    .map(|_| ())
    .ok_or_else(|| format!("{kind:?} never became the current event"))
}

pub(crate) fn a_page_moves_its_window_from_the_press_that_hit_it_whatever_is_current_later(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let frame = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(300.0, 200.0));
    let window = DragProbe::new(main_thread, frame);
    let content = window.contentView().ok_or("no content view")?;
    let parent = AppkitParent::find(Retained::as_ptr(&content).addr(), main_thread)
        .ok_or("the content view was not found")?;
    let clip = PageClip::within(&parent, None).map_err(|error| error.to_string())?;
    clip.set_frame([0.0, 0.0, 200.0, 100.0]);
    let clip_view = content.subviews().to_vec().pop().ok_or("no clip view")?;
    let frame = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(200.0, 100.0));
    clip_view.addSubview(&NSView::initWithFrame(main_thread.alloc(), frame));
    let pressed = |at: NSPoint| -> Result<(), String> {
        made_current(main_thread, (NSEventType::LeftMouseDown, at))?;
        content.hitTest(at);
        made_current(main_thread, (NSEventType::MouseMoved, at))
    };
    pressed(BESIDE)?;
    clip.move_window();
    let beside = window.dragged().len();
    pressed(PRESS)?;
    clip.move_window();
    clip.move_window();
    let dragged = window.dragged();
    match (beside, dragged.as_slice()) {
        (0, [(NSEventType::LeftMouseDown, at)]) if *at == PRESS => Ok(()),
        other => Err(format!(
            "the window was dragged by (beside, page) {other:?}"
        )),
    }
}
