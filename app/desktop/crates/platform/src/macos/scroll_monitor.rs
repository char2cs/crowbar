use std::ptr::NonNull;

use block2::RcBlock;
use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2::runtime::AnyObject;
use objc2_app_kit::{NSEvent, NSEventMask, NSEventModifierFlags, NSEventPhase, NSView};

use crate::error::Error;
use crate::macos::appkit_parent::AppkitParent;
use crate::scroll_phase::ScrollPhase;
use crate::scroll_sample::ScrollSample;
use crate::scroll_verdict::ScrollVerdict;

#[derive(Debug)]
pub struct ScrollMonitor(Retained<AnyObject>);

impl ScrollMonitor {
    #[expect(
        unsafe_code,
        reason = "AppKit's event monitor is a block over raw events"
    )]
    pub fn watch(heard: Box<dyn Fn(ScrollSample) -> ScrollVerdict>) -> Result<Self, Error> {
        let main_thread = MainThreadMarker::new().ok_or(Error::Monitor)?;
        let block = RcBlock::new(move |event: NonNull<NSEvent>| {
            // SAFETY: AppKit hands the monitor an event that lives through the call.
            let seen = unsafe { event.as_ref() };
            let verdict = sample_of(seen, main_thread).map(&heard);
            passed_on(event, verdict)
        });
        let mask = NSEventMask::ScrollWheel;
        // SAFETY: the block returns the event it was given or null.
        let monitor =
            unsafe { NSEvent::addLocalMonitorForEventsMatchingMask_handler(mask, &block) };
        monitor.map(Self).ok_or(Error::Monitor)
    }

    #[must_use]
    pub fn window_view_of(view: usize) -> Option<usize> {
        let view = AppkitParent::find(view, MainThreadMarker::new()?)?;
        let content = view.window()?.contentView()?;
        Some(Retained::as_ptr(&content).addr())
    }
}

impl Drop for ScrollMonitor {
    #[expect(unsafe_code, reason = "removeMonitor takes an untyped object")]
    fn drop(&mut self) {
        // SAFETY: the object is the monitor AppKit returned, removed once.
        unsafe { NSEvent::removeMonitor(&self.0) };
    }
}

fn passed_on(
    event: NonNull<NSEvent>,
    verdict: Option<ScrollVerdict>,
) -> *mut NSEvent {
    if verdict == Some(ScrollVerdict::Swallow) {
        return std::ptr::null_mut();
    }
    event.as_ptr()
}

fn sample_of(
    event: &NSEvent,
    main_thread: MainThreadMarker,
) -> Option<ScrollSample> {
    if !event.hasPreciseScrollingDeltas() {
        return None;
    }
    let phase = phase_of(event.phase(), event.momentumPhase())?;
    let at = event.locationInWindow();
    let content = event
        .window(main_thread)
        .and_then(|window| window.contentView());
    let position = content
        .as_deref()
        .map_or((at.x, at.y), |content| from_top_of(content, at));
    Some(ScrollSample {
        window_view: content.as_ref().map(|view| Retained::as_ptr(view).addr()),
        position,
        dx: event.scrollingDeltaX(),
        dy: event.scrollingDeltaY(),
        phase,
        inverted: event.isDirectionInvertedFromDevice(),
        ctrl: event
            .modifierFlags()
            .contains(NSEventModifierFlags::Control),
        at: event.timestamp(),
    })
}

fn from_top_of(
    content: &NSView,
    in_window: objc2_foundation::NSPoint,
) -> (f64, f64) {
    let local = content.convertPoint_fromView(in_window, None);
    if content.isFlipped() {
        return (local.x, local.y);
    }
    (local.x, content.bounds().size.height - local.y)
}

fn phase_of(
    touch: NSEventPhase,
    momentum: NSEventPhase,
) -> Option<ScrollPhase> {
    if momentum != NSEventPhase::None {
        return Some(ScrollPhase::Momentum);
    }
    let moving = NSEventPhase::Changed.union(NSEventPhase::Stationary);
    [
        (NSEventPhase::MayBegin, ScrollPhase::MayBegin),
        (NSEventPhase::Began, ScrollPhase::Began),
        (moving, ScrollPhase::Changed),
        (NSEventPhase::Ended, ScrollPhase::Ended),
        (NSEventPhase::Cancelled, ScrollPhase::Cancelled),
    ]
    .into_iter()
    .find_map(|(flag, phase)| touch.intersects(flag).then_some(phase))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_momentum_event_is_momentum_and_a_phaseless_one_is_no_gesture() {
        let cases = [
            (NSEventPhase::MayBegin, Some(ScrollPhase::MayBegin)),
            (NSEventPhase::Began, Some(ScrollPhase::Began)),
            (NSEventPhase::Stationary, Some(ScrollPhase::Changed)),
            (NSEventPhase::Changed, Some(ScrollPhase::Changed)),
            (NSEventPhase::Ended, Some(ScrollPhase::Ended)),
            (NSEventPhase::Cancelled, Some(ScrollPhase::Cancelled)),
            (NSEventPhase::None, None),
        ];
        for (touch, want) in cases {
            assert_eq!(phase_of(touch, NSEventPhase::None), want, "{touch:?}");
        }
        let coasting = phase_of(NSEventPhase::None, NSEventPhase::Ended);
        assert_eq!(coasting, Some(ScrollPhase::Momentum), "its end too");
    }

    #[test]
    fn a_monitor_is_refused_off_the_main_thread() {
        let watched = std::thread::spawn(|| {
            ScrollMonitor::watch(Box::new(|_| ScrollVerdict::Pass)).map(drop)
        });
        assert!(matches!(watched.join(), Ok(Err(Error::Monitor))), "refused");
    }

    #[test]
    fn no_window_is_named_off_the_main_thread() {
        let named = std::thread::spawn(|| ScrollMonitor::window_view_of(1));
        assert_eq!(named.join().ok(), Some(None));
    }
}
