use std::ffi::CStr;
use std::ptr;

use objc2::runtime::{AnyObject, Sel};
use objc2::{msg_send, sel};
use objc2_ui_kit::{UIEvent, UITouchPhase, UIView};

use crate::ios::page::uikit_parent::UikitParent;
use crate::macos::apple::{replace, untyped};

pub fn log_touches(parent: &UikitParent) {
    let Some(window) = parent.view().window() else {
        return tracing::error!("TOUCHLOG no window");
    };
    let window: &AnyObject = window.as_ref();
    let with: extern "C-unwind" fn(_, _, _) = sent;
    replace(
        window.class(),
        (sel!(sendEvent:), sel!(crowbarSendEvent:)),
        untyped(with as *const ()),
    );
    tracing::info!("TOUCHLOG on {}", name(window));
}

#[expect(unsafe_code, reason = "calls the method this one replaced")]
extern "C-unwind" fn sent(
    window: &AnyObject,
    _: Sel,
    event: &UIEvent,
) {
    tell("before", event);
    // SAFETY: the kept method is the original, with the same signature.
    let () = unsafe { msg_send![window, crowbarSendEvent: event] };
    tell("after", event);
}

fn name(object: &AnyObject) -> &'static str {
    let name: &'static CStr = object.class().name();
    name.to_str().unwrap_or("?")
}

fn tell(
    when: &str,
    event: &UIEvent,
) {
    for touch in event.allTouches().into_iter().flatten() {
        let phase = touch.phase();
        if phase == UITouchPhase::Stationary {
            continue;
        }
        let id = ptr::from_ref(&*touch).addr();
        let view: Option<objc2::rc::Retained<UIView>> = touch.view();
        let at = touch.locationInView(None);
        tracing::info!(
            "TOUCHLOG {when} id={id:x} phase={} at={},{} stamp={} view={} window={}",
            phase.0,
            at.x,
            at.y,
            touch.timestamp(),
            view.as_ref().map_or("none", |view| name(view.as_ref())),
            touch.window().is_some()
        );
        for gesture in touch.gestureRecognizers().into_iter().flatten() {
            tracing::info!(
                "TOUCHLOG   {when} id={id:x} {} {:x} on {} state={} enabled={} ends_late={} begins_late={} cancels={} touches={}",
                name(gesture.as_ref()),
                ptr::from_ref(&*gesture).addr(),
                gesture.view().map_or("none", |view| name(view.as_ref())),
                gesture.state().0,
                gesture.isEnabled(),
                gesture.delaysTouchesEnded(),
                gesture.delaysTouchesBegan(),
                gesture.cancelsTouchesInView(),
                gesture.numberOfTouches()
            );
        }
    }
}
