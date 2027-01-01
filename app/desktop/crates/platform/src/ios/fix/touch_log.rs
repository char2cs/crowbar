use std::backtrace::Backtrace;
use std::cell::Cell;
use std::ptr;

use objc2::runtime::{AnyObject, Imp, MessageReceiver as _, Sel};
use objc2::sel;
use objc2_foundation::NSSet;
use objc2_ui_kit::{UIEvent, UITouch};

use crate::ios::page::uikit_parent::UikitParent;
use crate::macos::apple::{replace, untyped};

type Touched = extern "C-unwind" fn(&AnyObject, Sel, &NSSet<UITouch>, Option<&UIEvent>);

thread_local! {
    static INSIDE: Cell<u32> = const { Cell::new(0) };
}

pub fn log_touches(parent: &UikitParent) {
    let view: &AnyObject = parent.view();
    let methods: [(Sel, Sel, Touched); 4] = [
        (
            sel!(touchesBegan:withEvent:),
            sel!(crowbarTouchesBegan:withEvent:),
            began,
        ),
        (
            sel!(touchesMoved:withEvent:),
            sel!(crowbarTouchesMoved:withEvent:),
            moved,
        ),
        (
            sel!(touchesEnded:withEvent:),
            sel!(crowbarTouchesEnded:withEvent:),
            ended,
        ),
        (
            sel!(touchesCancelled:withEvent:),
            sel!(crowbarTouchesCancelled:withEvent:),
            cancelled,
        ),
    ];
    for (name, kept, with) in methods {
        let with: Imp = untyped(with as *const ());
        replace(view.class(), (name, kept), with);
    }
    tracing::info!("TOUCHLOG on");
}

extern "C-unwind" fn began(
    view: &AnyObject,
    _: Sel,
    touches: &NSSet<UITouch>,
    event: Option<&UIEvent>,
) {
    let kept = sel!(crowbarTouchesBegan:withEvent:);
    hand_on(("began", kept), view, touches, event);
}

extern "C-unwind" fn moved(
    view: &AnyObject,
    _: Sel,
    touches: &NSSet<UITouch>,
    event: Option<&UIEvent>,
) {
    let kept = sel!(crowbarTouchesMoved:withEvent:);
    hand_on(("moved", kept), view, touches, event);
}

extern "C-unwind" fn ended(
    view: &AnyObject,
    _: Sel,
    touches: &NSSet<UITouch>,
    event: Option<&UIEvent>,
) {
    let kept = sel!(crowbarTouchesEnded:withEvent:);
    hand_on(("ended", kept), view, touches, event);
}

extern "C-unwind" fn cancelled(
    view: &AnyObject,
    _: Sel,
    touches: &NSSet<UITouch>,
    event: Option<&UIEvent>,
) {
    let kept = sel!(crowbarTouchesCancelled:withEvent:);
    hand_on(("cancelled", kept), view, touches, event);
}

#[expect(unsafe_code, reason = "calls the method this one replaced")]
fn hand_on(
    (call, kept): (&str, Sel),
    view: &AnyObject,
    touches: &NSSet<UITouch>,
    event: Option<&UIEvent>,
) {
    let inside = INSIDE.get();
    for touch in touches {
        let (phase, stamp) = (touch.phase().0, touch.timestamp());
        let id = ptr::from_ref::<UITouch>(&touch) as usize;
        tracing::info!("TOUCHLOG in {call} id={id:x} phase={phase} stamp={stamp} inside={inside}");
    }
    if inside > 0 || call == "cancelled" {
        let stack = Backtrace::force_capture();
        tracing::info!("TOUCHLOG stack of {call} inside={inside}\n{stack}");
    }
    INSIDE.set(inside + 1);
    let event = event.map_or(ptr::null(), ptr::from_ref);
    // SAFETY: the kept method is the original, with the same signature.
    let () = unsafe { view.send_message(kept, (touches, event)) };
    INSIDE.set(inside);
    tracing::info!("TOUCHLOG out {call} inside={inside}");
}
