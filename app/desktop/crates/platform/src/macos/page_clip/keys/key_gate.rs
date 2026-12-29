use objc2::rc::Retained;
use objc2::runtime::{AnyClass, Bool, Sel};
use objc2::{Message as _, msg_send, sel};
use objc2_app_kit::{NSResponder, NSView, NSWindow};

use crate::error::Error;
use crate::macos::page_clip::keys::key_owner::KeyOwner;
use crate::macos::page_clip::{ClipView, PageClip};
use crate::macos::runtime::{replace, untyped};

#[expect(unsafe_code, reason = "asks a window its class")]
pub(crate) fn guard(window: &NSWindow) {
    // SAFETY: `class` returns the window's class, which lives for the process.
    guard_class(unsafe { msg_send![window, class] });
}

fn guard_class(class: &AnyClass) {
    replace(
        class,
        (sel!(makeFirstResponder:), sel!(crowbarMakeFirstResponder:)),
        untyped(make_first_unless_page_asks as *const ()),
    );
}

#[expect(unsafe_code, reason = "calls the method this one replaced")]
fn make_first(
    window: &NSWindow,
    responder: Option<&NSResponder>,
) -> Bool {
    // SAFETY: the kept method is the original, with the same signature.
    unsafe { msg_send![window, crowbarMakeFirstResponder: responder] }
}

extern "C-unwind" fn make_first_unless_page_asks(
    window: &NSWindow,
    _selector: Sel,
    responder: Option<&NSResponder>,
) -> Bool {
    let clip = responder.and_then(clip_around);
    if clip.is_some_and(|clip| !clip.may_ask(window)) {
        return Bool::NO;
    }
    make_first(window, responder)
}

#[expect(unsafe_code, reason = "reads the superviews")]
fn clip_around(responder: &NSResponder) -> Option<Retained<ClipView>> {
    let view = responder.downcast_ref::<NSView>()?.retain();
    // SAFETY: the superviews are read on the main thread, which owns the tree.
    let above = |view: &Retained<NSView>| unsafe { view.superview() };
    std::iter::successors(Some(view), above).find_map(|view| view.downcast::<ClipView>().ok())
}

impl ClipView {
    fn may_ask(
        &self,
        window: &NSWindow,
    ) -> bool {
        let owner = match window.firstResponder() {
            _ if self.holds_keys(window) => KeyOwner::ThisPage,
            Some(held) if !std::ptr::addr_eq(Retained::as_ptr(&held), window) => KeyOwner::Another,
            _ => KeyOwner::Nobody,
        };
        owner.lets_a_page_ask(|| self.isHiddenOrHasHiddenAncestor())
    }

    fn holds_keys(
        &self,
        window: &NSWindow,
    ) -> bool {
        let held = window.firstResponder();
        let held = held.and_then(|held| held.downcast::<NSView>().ok());
        held.is_some_and(|held| held.isDescendantOf(self))
    }

    pub(crate) fn take_keys(&self) -> Result<(), Error> {
        let window = self.window().ok_or(Error::Keyboard)?;
        let page = self.subviews().lastObject().ok_or(Error::Keyboard)?;
        let given = make_first(&window, Some(&page)).as_bool();
        (given && self.holds_keys(&window))
            .then_some(())
            .ok_or(Error::Keyboard)
    }
}

impl PageClip {
    pub fn take_keys(&self) -> Result<(), Error> {
        self.0.take_keys()
    }
}

#[cfg(test)]
mod tests {
    use objc2::ClassType as _;
    use objc2::runtime::ClassBuilder;

    use super::*;

    #[test]
    fn a_guarded_window_class_answers_anew_and_keeps_what_it_answered_before() {
        let probe = ClassBuilder::new(c"CrowbarGateProbe", NSWindow::class());
        let class = probe.expect("declared").register();
        let ask = sel!(makeFirstResponder:);
        let method = |selector: Sel| class.instance_method(selector).expect("answered");
        let before = method(ask).implementation() as usize;
        guard_class(class);
        guard_class(class);
        let kept = method(sel!(crowbarMakeFirstResponder:)).implementation() as usize;
        assert_eq!(kept, before, "kept");
        assert_ne!(method(ask).implementation() as usize, before, "guarded");
    }
}
