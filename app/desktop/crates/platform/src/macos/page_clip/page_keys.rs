use objc2::ffi;
use objc2::runtime::{AnyClass, Bool, Imp, Sel};
use objc2::{msg_send, sel};
use objc2_app_kit::{NSEvent, NSEventModifierFlags, NSView};

use crate::macos::appkit_parent::AppkitParent;
use crate::macos::page_clip::PageClip;

#[expect(unsafe_code, reason = "reads the superview")]
fn hand_keys_up(view: &NSView) {
    // SAFETY: the superview is read on the main thread, which owns the tree.
    let parent = unsafe { view.superview() };
    if let Some(window) = view.window() {
        window.makeFirstResponder(parent.as_deref().map(|view| &**view));
    }
}

impl PageClip {
    pub fn hand_keys_to_parent(&self) {
        hand_keys_up(&self.0);
    }

    pub fn move_into(
        &self,
        holder: &AppkitParent,
    ) {
        holder.view().addSubview(&self.0);
        keep_from_holder(holder.view());
    }
}

// PLATFORM: macos the holder is asked for a key before the page it holds, and takes back only a chord, as a key equivalent: gpui drops a keyDown repeating one.
fn keep_from_holder(holder: &NSView) {
    // SAFETY: `class` returns the view's class, which lives for the process.
    #[expect(unsafe_code, reason = "asks a view its class")]
    let class: &AnyClass = unsafe { msg_send![holder, class] };
    replace(
        class,
        (
            sel!(performKeyEquivalent:),
            sel!(crowbarPerformKeyEquivalent:),
        ),
        untyped(perform_unless_page as *const ()),
    );
    replace(
        class,
        (sel!(keyDown:), sel!(crowbarKeyDown:)),
        untyped(press_unless_page as *const ()),
    );
}

#[expect(unsafe_code, reason = "a method is installed as an untyped pointer")]
fn untyped(method: *const ()) -> Imp {
    // SAFETY: both are function pointers; the runtime calls it with its method's signature.
    unsafe { std::mem::transmute::<*const (), Imp>(method) }
}

// PLATFORM: macos the original is kept under `kept`; a class that has it was done before.
#[expect(unsafe_code, reason = "adds and replaces methods of a live class")]
fn replace(
    class: &AnyClass,
    (name, kept): (Sel, Sel),
    with: Imp,
) {
    let Some(original) = class.instance_method(name) else {
        return;
    };
    let class = std::ptr::from_ref(class).cast_mut();
    // SAFETY: a live method has a type encoding that lives as long as it.
    let types = unsafe { ffi::method_getTypeEncoding(original) };
    // SAFETY: the implementation and encoding are the original method's own.
    let added = unsafe { ffi::class_addMethod(class, kept, original.implementation(), types) };
    if added.as_bool() {
        // SAFETY: the replacement has the method's signature and type encoding.
        unsafe { ffi::class_replaceMethod(class, name, with, types) };
    }
}

// PLATFORM: macos the holder draws itself, so a subview with the keyboard is a page.
fn page_holds_keys(holder: &NSView) -> bool {
    let responder = holder.window().and_then(|window| window.firstResponder());
    let held = responder.and_then(|responder| responder.downcast::<NSView>().ok());
    held.is_some_and(|held| !std::ptr::eq(&raw const *held, holder) && held.isDescendantOf(holder))
}

fn is_chord(flags: NSEventModifierFlags) -> bool {
    flags.intersects(NSEventModifierFlags::Command | NSEventModifierFlags::Control)
}

#[expect(unsafe_code, reason = "calls the method this one replaced")]
extern "C-unwind" fn perform_unless_page(
    holder: &NSView,
    _selector: Sel,
    event: &NSEvent,
) -> Bool {
    if page_holds_keys(holder) {
        return Bool::NO;
    }
    // SAFETY: the kept method is the original, with the same signature.
    unsafe { msg_send![holder, crowbarPerformKeyEquivalent: event] }
}

#[expect(unsafe_code, reason = "calls the method this one replaced")]
extern "C-unwind" fn press_unless_page(
    holder: &NSView,
    _selector: Sel,
    event: &NSEvent,
) {
    if !page_holds_keys(holder) {
        // SAFETY: the kept method is the original, with the same signature.
        let (): () = unsafe { msg_send![holder, crowbarKeyDown: event] };
        return;
    }
    if is_chord(event.modifierFlags()) {
        // SAFETY: the kept method is the original, with the same signature.
        let _: Bool = unsafe { msg_send![holder, crowbarPerformKeyEquivalent: event] };
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_command_and_control_make_a_chord() {
        let function = NSEventModifierFlags::Function;
        assert!(is_chord(function | NSEventModifierFlags::Command));
        assert!(is_chord(NSEventModifierFlags::Control));
        assert!(!is_chord(function | NSEventModifierFlags::Shift));
        assert!(!is_chord(NSEventModifierFlags::Option));
    }
}
