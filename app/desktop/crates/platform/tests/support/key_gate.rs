use std::cell::Cell;
use std::rc::Rc;

use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{NSEventType, NSTextView, NSView, NSWindow};
use objc2_foundation::{NSPoint, NSRect, NSSize};
use platform::{AppkitParent, OnPress, PageClip};

use crate::appkit::{clipped, view_of_clip, windowed};
use crate::page_moves::made_current;

const IN_THE_PAGE: NSPoint = NSPoint::new(20.0, 170.0);
const PAGE: [f64; 4] = [0.0, 0.0, 200.0, 100.0];

fn text(
    main_thread: MainThreadMarker,
    holder: &NSView,
) -> Retained<NSTextView> {
    let frame = NSRect::new(NSPoint::ZERO, NSSize::new(PAGE[2], PAGE[3]));
    let text = NSTextView::initWithFrame(main_thread.alloc(), frame);
    holder.addSubview(&text);
    text
}

fn holds(
    window: &NSWindow,
    view: &NSTextView,
) -> bool {
    window
        .firstResponder()
        .is_some_and(|held| std::ptr::addr_eq(Retained::as_ptr(&held), view))
}

fn held(
    window: &NSWindow,
    view: &NSTextView,
    what: &str,
) -> Result<(), String> {
    holds(window, view)
        .then_some(())
        .ok_or_else(|| format!("{what}: {:?} holds the keys", window.firstResponder()))
}

fn takes(
    window: &NSWindow,
    view: &NSTextView,
    what: &str,
) -> Result<(), String> {
    if !window.makeFirstResponder(Some(view)) {
        return Err(format!("{what} was refused the keys"));
    }
    held(window, view, what)
}

fn refused(
    window: &NSWindow,
    view: &NSTextView,
    what: &str,
) -> Result<(), String> {
    let before = window.firstResponder();
    let taken = window.makeFirstResponder(Some(view));
    let after = window.firstResponder();
    (!taken && before == after)
        .then_some(())
        .ok_or_else(|| format!("{what} moved the keys from {before:?} to {after:?}"))
}

fn given(clip: &PageClip) -> Result<(), String> {
    clip.take_keys().map_err(|error| error.to_string())
}

pub(crate) fn a_page_that_asks_is_refused_the_keys_another_view_holds(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (window, content, clip) = clipped(main_thread)?;
    let page = text(main_thread, &*view_of_clip(&content)?);
    let field = text(main_thread, &content);
    takes(&window, &field, "a view of the window")?;
    for (set, what) in [
        (PageClip::hide as fn(&PageClip), "a hidden page"),
        (PageClip::show, "a shown page"),
    ] {
        set(&clip);
        refused(&window, &page, what)?;
    }
    given(&clip)?;
    held(&window, &page, "after the hand-over")?;
    takes(&window, &page, "a page that has the keys")
}

pub(crate) fn a_page_is_refused_the_keys_the_page_beside_it_holds(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (window, content, clip) = clipped(main_thread)?;
    let page = text(main_thread, &*view_of_clip(&content)?);
    let parent = AppkitParent::find(Retained::as_ptr(&content).addr(), main_thread)
        .ok_or("the content view was not found")?;
    let _beside = PageClip::within(&parent, None).map_err(|error| error.to_string())?;
    let other = text(main_thread, &*view_of_clip(&content)?);
    given(&clip)?;
    held(&window, &page, "after the hand-over")?;
    refused(&window, &other, "the page beside it")
}

pub(crate) fn a_press_in_a_page_gives_it_the_keys_before_it_is_reported(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (window, content) = windowed(main_thread);
    let parent = AppkitParent::find(Retained::as_ptr(&content).addr(), main_thread)
        .ok_or("the content view was not found")?;
    let field = text(main_thread, &content);
    field.setFrame(NSRect::ZERO);
    let held_at_report = Rc::new(Cell::new(None));
    let (reported, pressed) = (Rc::clone(&held_at_report), window.clone());
    let typing = field.clone();
    let on_press = OnPress::new(move || reported.set(Some(!holds(&pressed, &typing))));
    let clip = PageClip::within(&parent, Some(on_press)).map_err(|error| error.to_string())?;
    clip.set_frame(PAGE);
    let page = text(main_thread, &*view_of_clip(&content)?);
    for button in [
        NSEventType::LeftMouseDown,
        NSEventType::RightMouseDown,
        NSEventType::OtherMouseDown,
    ] {
        takes(&window, &field, "a view of the window")?;
        held_at_report.set(None);
        made_current(main_thread, (button, IN_THE_PAGE))?;
        content.hitTest(IN_THE_PAGE);
        held(&window, &page, &format!("after {button:?}"))?;
        (held_at_report.get() == Some(true))
            .then_some(())
            .ok_or_else(|| format!("{button:?} was not reported after the hand-over"))?;
    }
    made_current(main_thread, (NSEventType::MouseMoved, IN_THE_PAGE))?;
    takes(&window, &field, "a view of the window")?;
    content.hitTest(IN_THE_PAGE);
    held(&window, &field, "after a move over the page")
}

pub(crate) fn only_a_visible_page_may_take_keys_nobody_holds(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (window, content, clip) = clipped(main_thread)?;
    let page = text(main_thread, &*view_of_clip(&content)?);
    window.makeFirstResponder(None);
    clip.hide();
    refused(&window, &page, "a hidden page")?;
    clip.show();
    takes(&window, &page, "a visible page")
}
