#![expect(
    unsafe_code,
    reason = "replaces two key methods of the view that holds the pages"
)]

use std::ffi::c_char;
use std::sync::OnceLock;

use objc2::ffi;
use objc2::runtime::{AnyClass, Bool, Imp, Method, Sel};
use objc2::{msg_send, sel};
use objc2_app_kit::{NSEvent, NSEventModifierFlags, NSView};

use crate::macos::page_clip::page_holds_keys;

type Perform = unsafe extern "C-unwind" fn(&NSView, Sel, &NSEvent) -> Bool;
type Press = unsafe extern "C-unwind" fn(&NSView, Sel, &NSEvent);

#[derive(Clone, Copy)]
struct Holder {
    perform: Perform,
    press: Press,
}

static HOLDER: OnceLock<Holder> = OnceLock::new();

// PLATFORM: macos the holder types arrows and the like into a focused page as control characters, when asked first and when the page passes one back.
pub(crate) fn keep_from_holder(view: &NSView) {
    // SAFETY: `class` returns the view's class, which lives for the process.
    let class: &AnyClass = unsafe { msg_send![view, class] };
    let (equivalent, down) = (sel!(performKeyEquivalent:), sel!(keyDown:));
    let (Some(perform), Some(press)) = (
        class.instance_method(equivalent),
        class.instance_method(down),
    ) else {
        return;
    };
    HOLDER.get_or_init(|| {
        let originals = Holder {
            perform: as_perform(perform.implementation()),
            press: as_press(press.implementation()),
        };
        replace(class, perform, as_imp_of_perform(perform_unless_page));
        replace(class, press, as_imp_of_press(press_unless_page));
        originals
    });
}

fn as_perform(imp: Imp) -> Perform {
    // SAFETY: taken from `performKeyEquivalent:`, which takes an event and returns a BOOL.
    unsafe { std::mem::transmute::<Imp, Perform>(imp) }
}

fn as_press(imp: Imp) -> Press {
    // SAFETY: taken from `keyDown:`, which takes an event and returns nothing.
    unsafe { std::mem::transmute::<Imp, Press>(imp) }
}

fn as_imp_of_perform(perform: Perform) -> Imp {
    // SAFETY: an `Imp` is an untyped method pointer, called only with this signature.
    unsafe { std::mem::transmute::<Perform, Imp>(perform) }
}

fn as_imp_of_press(press: Press) -> Imp {
    // SAFETY: an `Imp` is an untyped method pointer, called only with this signature.
    unsafe { std::mem::transmute::<Press, Imp>(press) }
}

fn replace(
    class: &AnyClass,
    method: &Method,
    with: Imp,
) {
    let types = types_of(method);
    let class = std::ptr::from_ref(class).cast_mut();
    // SAFETY: the replacement has the method's signature and type encoding.
    unsafe { ffi::class_replaceMethod(class, method.name(), with, types) };
}

fn types_of(method: &Method) -> *const c_char {
    // SAFETY: a live method has a type encoding that lives as long as it.
    unsafe { ffi::method_getTypeEncoding(method) }
}

fn belongs_to_the_page(
    view: &NSView,
    event: &NSEvent,
) -> bool {
    !is_chord(event.modifierFlags()) && page_holds_keys(view)
}

fn is_chord(flags: NSEventModifierFlags) -> bool {
    flags.intersects(NSEventModifierFlags::Command | NSEventModifierFlags::Control)
}

unsafe extern "C-unwind" fn perform_unless_page(
    view: &NSView,
    selector: Sel,
    event: &NSEvent,
) -> Bool {
    match HOLDER.get() {
        Some(holder) if !belongs_to_the_page(view, event) => {
            // SAFETY: the arguments are the ones AppKit gave this method.
            unsafe { (holder.perform)(view, selector, event) }
        },
        _ => Bool::NO,
    }
}

unsafe extern "C-unwind" fn press_unless_page(
    view: &NSView,
    selector: Sel,
    event: &NSEvent,
) {
    if let Some(holder) = HOLDER.get()
        && !belongs_to_the_page(view, event)
    {
        // SAFETY: the arguments are the ones AppKit gave this method.
        unsafe { (holder.press)(view, selector, event) }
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
