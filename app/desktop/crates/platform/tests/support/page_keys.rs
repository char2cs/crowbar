use std::cell::Cell;
use std::rc::Rc;

use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{
    NSButton, NSButtonType, NSEvent, NSEventModifierFlags, NSEventType, NSTextView, NSView,
    NSWindow,
};
use objc2_foundation::{NSPoint, ns_string};
use platform::{AppkitParent, OnPress, PageClip, SwallowingHolder};

use crate::appkit::{clipped, view_of_clip, windowed};

pub(crate) fn a_focused_page_is_asked_before_the_view_holding_it(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (window, holder, clip) = clipped(main_thread)?;
    view_of_clip(&holder)?.addSubview(&NSTextView::new(main_thread));
    let button = NSButton::new(main_thread);
    button.setButtonType(NSButtonType::Toggle);
    button.setKeyEquivalent(ns_string!("x"));
    holder.addSubview(&button);
    let plain = NSEventModifierFlags::empty();
    let cases = [
        ("a page's plain key", true, plain, false),
        (
            "a page's shifted key",
            true,
            NSEventModifierFlags::Shift,
            false,
        ),
        ("a page's chord", true, NSEventModifierFlags::Command, false),
        ("the holder's own key", false, plain, true),
    ];
    for (name, in_page, flags, want) in cases {
        focus(&window, in_page.then_some(&clip))?;
        button.setKeyEquivalentModifierMask(flags);
        let kept = holder.performKeyEquivalent(&*press(flags)?) == want;
        kept.then_some(())
            .ok_or_else(|| format!("{name}: the holder taking it should be {want}"))?;
    }
    focus(&window, Some(&clip))?;
    a_chord_the_page_passes_back_reaches_the_holder(&holder, &button)
}

fn a_chord_the_page_passes_back_reaches_the_holder(
    holder: &NSView,
    button: &NSButton,
) -> Result<(), String> {
    let before = button.state();
    for flags in [NSEventModifierFlags::empty(), NSEventModifierFlags::Command] {
        button.setKeyEquivalentModifierMask(flags);
        holder.keyDown(&*press(flags)?);
        let reached = button.state() != before;
        let want = flags == NSEventModifierFlags::Command;
        (reached == want)
            .then_some(())
            .ok_or_else(|| format!("{flags:?} passed back reaching the holder should be {want}"))?;
    }
    Ok(())
}

pub(crate) fn a_key_that_follows_a_link_is_reported_as_a_press(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (_window, content, _clip) = clipped(main_thread)?;
    let parent = AppkitParent::find(std::ptr::from_ref(&*content).addr(), main_thread)
        .ok_or("the content view was not found")?;
    let heard = Rc::new(Cell::new(0));
    let counted = Rc::clone(&heard);
    let on_press = OnPress::new(move || counted.set(counted.get() + 1));
    let clip = PageClip::within(&parent, Some(on_press)).map_err(|error| error.to_string())?;
    let page = NSTextView::new(main_thread);
    let held = content.subviews().lastObject().ok_or("no clip")?;
    held.addSubview(&page);
    clip.report_keys();
    for (key, want) in [(36, 1), (76, 2), (49, 3), (7, 3)] {
        page.keyDown(&*key_down(NSEventModifierFlags::empty(), key)?);
        (heard.get() == want)
            .then_some(())
            .ok_or_else(|| format!("after key {key}: {} presses, not {want}", heard.get()))?;
    }
    Ok(())
}

fn press(flags: NSEventModifierFlags) -> Result<Retained<NSEvent>, String> {
    key_down(flags, 7)
}

fn key_down(
    flags: NSEventModifierFlags,
    key: u16,
) -> Result<Retained<NSEvent>, String> {
    let characters = ns_string!("x");
    NSEvent::keyEventWithType_location_modifierFlags_timestamp_windowNumber_context_characters_charactersIgnoringModifiers_isARepeat_keyCode(
        NSEventType::KeyDown,
        NSPoint::new(0.0, 0.0),
        flags,
        0.0,
        0,
        None,
        characters,
        characters,
        false,
        key,
    )
    .ok_or_else(|| "no key event".into())
}

fn focus(
    window: &NSWindow,
    page: Option<&PageClip>,
) -> Result<(), String> {
    window.makeFirstResponder(None);
    page.map_or(Ok(()), PageClip::take_keys)
        .map_err(|error| error.to_string())
}

pub(crate) fn a_command_the_page_leaves_passes_the_view_holding_it(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (window, content) = windowed(main_thread);
    let after = NSButton::new(main_thread);
    after.setButtonType(NSButtonType::Toggle);
    content.addSubview(&after);
    let holding = SwallowingHolder::within(&content, &after, main_thread)
        .ok_or("the holder class is already declared")?;
    let holder = holding.view();
    let parent = AppkitParent::find(std::ptr::from_ref(holder).addr(), main_thread)
        .ok_or("the holder was not found")?;
    let clip = PageClip::within(&parent, None).map_err(|error| error.to_string())?;
    clip.move_into(&parent);
    let page = NSTextView::new(main_thread);
    view_of_clip(holder)?.addSubview(&page);
    for (name, in_page, want) in [
        ("the holder's own command", false, false),
        ("a page's command", true, true),
    ] {
        focus(&window, in_page.then_some(&clip))?;
        let before = after.state();
        holding.perform_click();
        ((after.state() != before) == want)
            .then_some(())
            .ok_or_else(|| format!("{name}: passing the holder should be {want}"))?;
    }
    Ok(())
}
