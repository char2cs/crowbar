use objc2::runtime::{AnyClass, Bool, Imp, Sel};
use objc2::{msg_send, sel};
use objc2_app_kit::{NSEvent, NSEventModifierFlags, NSStandardKeyBindingResponding as _, NSView};

use crate::macos::page_clip::PageClip;
use crate::macos::runtime::replace;
use crate::macos::window::appkit_parent::AppkitParent;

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
    replace(
        class,
        (
            sel!(doCommandBySelector:),
            sel!(crowbarDoCommandBySelector:),
        ),
        untyped(command_unless_page as *const ()),
    );
}

#[expect(unsafe_code, reason = "a method is installed as an untyped pointer")]
fn untyped(method: *const ()) -> Imp {
    // SAFETY: both are function pointers; the runtime calls it with its method's signature.
    unsafe { std::mem::transmute::<*const (), Imp>(method) }
}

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

#[expect(unsafe_code, reason = "calls the method this one replaced")]
extern "C-unwind" fn command_unless_page(
    holder: &NSView,
    _selector: Sel,
    command: Sel,
) {
    if !page_holds_keys(holder) {
        // SAFETY: the kept method is the original, with the same signature.
        let (): () = unsafe { msg_send![holder, crowbarDoCommandBySelector: command] };
        return;
    }
    // SAFETY: the next responder is read on the main thread, which owns the chain.
    if let Some(next) = unsafe { holder.nextResponder() } {
        // SAFETY: every responder takes a command by its selector.
        unsafe { next.doCommandBySelector(command) };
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
