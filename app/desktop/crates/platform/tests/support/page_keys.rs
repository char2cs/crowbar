use objc2::rc::Retained;
use objc2::runtime::{AnyClass, ClassBuilder, Sel};
use objc2::{ClassType as _, MainThreadMarker, msg_send, sel};
use objc2_app_kit::{
    NSButton, NSButtonType, NSEvent, NSEventModifierFlags, NSEventType, NSTextView, NSView,
};
use objc2_foundation::{NSPoint, ns_string};
use platform::{AppkitParent, PageClip};

use crate::appkit::{clipped, view_of_clip};

pub(crate) fn a_focused_page_is_asked_before_the_view_holding_it(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (window, holder, _clip) = clipped(main_thread)?;
    let button = NSButton::new(main_thread);
    button.setButtonType(NSButtonType::Toggle);
    button.setKeyEquivalent(ns_string!("x"));
    holder.addSubview(&button);
    let page = NSTextView::new(main_thread);
    view_of_clip(&holder)?.addSubview(&page);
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
        focus(&window, in_page.then_some(&page));
        button.setKeyEquivalentModifierMask(flags);
        let kept = holder.performKeyEquivalent(&*press(flags)?) == want;
        kept.then_some(())
            .ok_or_else(|| format!("{name}: the holder taking it should be {want}"))?;
    }
    a_chord_the_page_passes_back_reaches_the_holder((&window, &holder), (&button, &page))
}

fn a_chord_the_page_passes_back_reaches_the_holder(
    (window, holder): (&objc2_app_kit::NSWindow, &NSView),
    (button, page): (&NSButton, &Retained<NSTextView>),
) -> Result<(), String> {
    focus(window, Some(page));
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

fn press(flags: NSEventModifierFlags) -> Result<Retained<NSEvent>, String> {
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
        7,
    )
    .ok_or_else(|| "no key event".into())
}

fn focus(
    window: &objc2_app_kit::NSWindow,
    page: Option<&Retained<NSTextView>>,
) {
    window.makeFirstResponder(page.map(|page| &*****page));
}

extern "C-unwind" fn swallow(
    _: &NSView,
    _: Sel,
    _: Sel,
) {
}

#[expect(unsafe_code, reason = "declares a view class that keeps every command")]
fn swallowing_class() -> Result<&'static AnyClass, String> {
    let mut builder = ClassBuilder::new(c"CrowbarSwallowingHolder", NSView::class())
        .ok_or("the holder class is already declared")?;
    let method: extern "C-unwind" fn(_, _, _) = swallow;
    // SAFETY: the function's signature is the selector's.
    unsafe { builder.add_method(sel!(doCommandBySelector:), method) };
    Ok(builder.register())
}

#[expect(unsafe_code, reason = "makes and messages the declared view")]
pub(crate) fn a_command_the_page_leaves_passes_the_view_holding_it(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (window, content, _clip) = clipped(main_thread)?;
    let after = NSButton::new(main_thread);
    after.setButtonType(NSButtonType::Toggle);
    // SAFETY: `new` returns an instance of the NSView subclass just registered.
    let holder: Retained<NSView> = unsafe { msg_send![swallowing_class()?, new] };
    content.addSubview(&holder);
    content.addSubview(&after);
    // SAFETY: the content view keeps the button for as long as the holder passes to it.
    unsafe { holder.setNextResponder(Some(&after)) };
    let parent = AppkitParent::find(Retained::as_ptr(&holder).addr(), main_thread)
        .ok_or("the holder was not found")?;
    let clip = PageClip::within(&parent, None).map_err(|error| error.to_string())?;
    clip.move_into(&parent);
    let page = NSTextView::new(main_thread);
    view_of_clip(&holder)?.addSubview(&page);
    for (name, in_page, want) in [
        ("the holder's own command", false, false),
        ("a page's command", true, true),
    ] {
        focus(&window, in_page.then_some(&page));
        let before = after.state();
        // SAFETY: every view takes a command by its selector.
        let (): () = unsafe { msg_send![&holder, doCommandBySelector: sel!(performClick:)] };
        ((after.state() != before) == want)
            .then_some(())
            .ok_or_else(|| format!("{name}: passing the holder should be {want}"))?;
    }
    Ok(())
}
