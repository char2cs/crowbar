use std::cell::RefCell;
use std::ptr::NonNull;
use std::rc::Rc;

use block2::RcBlock;
use objc2::MainThreadMarker;
use objc2::rc::{Retained, Weak};
use objc2::runtime::AnyObject;
use objc2_app_kit::{
    NSEvent, NSEventMask, NSPanel, NSWindow, NSWindowCollectionBehavior, NSWindowOrderingMode,
    NSWindowStyleMask,
};
use objc2_foundation::NSPoint;
use raw_window_handle::RawWindowHandle;

use crate::error::Error;
use crate::intent::card::Card;
use crate::macos::window::appkit_parent::AppkitParent;

type Floats = Rc<RefCell<Vec<(Weak<NSWindow>, Vec<Card>)>>>;

#[derive(Debug)]
pub struct FloatPlacer {
    floats: Floats,
    main_thread: MainThreadMarker,
    monitor: Retained<AnyObject>,
}

impl FloatPlacer {
    #[expect(
        unsafe_code,
        reason = "AppKit's event monitor is a block over raw events"
    )]
    pub fn connect() -> Result<Self, Error> {
        let main_thread = MainThreadMarker::new().ok_or(Error::FloatPanel)?;
        let floats = Floats::default();
        let heard = Rc::clone(&floats);
        let block = RcBlock::new(move |event: NonNull<NSEvent>| {
            // SAFETY: AppKit hands the monitor an event that lives through the call.
            let at = on_screen(unsafe { event.as_ref() }, main_thread);
            let floats = heard.borrow();
            let alive = floats
                .iter()
                .filter_map(|(float, hit)| Some((float.load()?, hit)));
            alive.for_each(|(float, hit)| follow(&float, hit, at));
            event.as_ptr()
        });
        // SAFETY: the block returns the event it was given.
        let monitor = unsafe {
            NSEvent::addLocalMonitorForEventsMatchingMask_handler(NSEventMask::MouseMoved, &block)
        };
        let monitor = monitor.ok_or(Error::FloatPanel)?;
        Ok(Self {
            floats,
            main_thread,
            monitor,
        })
    }

    pub fn cover(
        &self,
        float: RawWindowHandle,
        owner: RawWindowHandle,
    ) -> Result<(), Error> {
        let (float, owner) = (self.parent(float)?, self.parent(owner)?);
        let float_window = float.window().ok_or(Error::ForeignWindow)?;
        let owner_window = owner.window().ok_or(Error::ForeignWindow)?;
        let below = owner.view();
        let frame =
            owner_window.convertRectToScreen(below.convertRect_toView(below.bounds(), None));
        if !same(float_window.parentWindow(), &owner_window) {
            adopt(&owner_window, &float_window)?;
        }
        if float_window.frame() != frame {
            float_window.setFrame_display(frame, true);
        }
        Ok(())
    }

    pub fn shape(
        &self,
        float: RawWindowHandle,
        _seen: &[Card],
        hit: &[Card],
    ) -> Result<(), Error> {
        let window = self.parent(float)?.window().ok_or(Error::ForeignWindow)?;
        let mut floats = self.floats.borrow_mut();
        floats.retain(|(known, _)| known.load().is_some());
        let found = floats
            .iter_mut()
            .find(|(known, _)| same(known.load(), &window));
        match found {
            Some((_, cards)) => hit.clone_into(cards),
            None => floats.push((Weak::from_retained(&window), hit.to_vec())),
        }
        follow(&window, hit, NSEvent::mouseLocation());
        Ok(())
    }

    pub fn wake(
        &self,
        float: RawWindowHandle,
    ) -> Result<(), Error> {
        self.parent(float)?.view().setNeedsDisplay(true);
        Ok(())
    }

    fn parent(
        &self,
        handle: RawWindowHandle,
    ) -> Result<AppkitParent, Error> {
        let RawWindowHandle::AppKit(handle) = handle else {
            return Err(Error::ForeignWindow);
        };
        AppkitParent::find(handle.ns_view.as_ptr().addr(), self.main_thread)
            .ok_or(Error::ForeignWindow)
    }
}

impl Drop for FloatPlacer {
    #[expect(unsafe_code, reason = "removeMonitor takes an untyped object")]
    fn drop(&mut self) {
        // SAFETY: the object is the monitor AppKit returned, removed once.
        unsafe { NSEvent::removeMonitor(&self.monitor) };
    }
}

fn same(
    found: Option<Retained<NSWindow>>,
    window: &NSWindow,
) -> bool {
    found.is_some_and(|found| std::ptr::eq(Retained::as_ptr(&found), std::ptr::from_ref(window)))
}

#[expect(unsafe_code, reason = "addChildWindow is unsafe in objc2")]
fn adopt(
    owner: &NSWindow,
    float: &NSWindow,
) -> Result<(), Error> {
    tame(float, owner)?;
    // SAFETY: both windows are open, and the owner keeps the float above it until either closes.
    unsafe { owner.addChildWindow_ordered(float, NSWindowOrderingMode::Above) };
    Ok(())
}

fn tame(
    float: &NSWindow,
    owner: &NSWindow,
) -> Result<(), Error> {
    let panel = float
        .downcast_ref::<NSPanel>()
        .ok_or(Error::ForeignWindow)?;
    panel.setStyleMask(NSWindowStyleMask::Borderless | NSWindowStyleMask::NonactivatingPanel);
    panel.setBecomesKeyOnlyIfNeeded(true);
    panel.setHasShadow(false);
    let spaces = owner.collectionBehavior() & NSWindowCollectionBehavior::CanJoinAllSpaces;
    panel.setCollectionBehavior(NSWindowCollectionBehavior::FullScreenAuxiliary | spaces);
    Ok(())
}

fn follow(
    float: &NSWindow,
    hit: &[Card],
    at: NSPoint,
) {
    let local = float.convertPointFromScreen(at);
    let scale = float.backingScaleFactor();
    let from_top = (
        local.x * scale,
        (float.frame().size.height - local.y) * scale,
    );
    let ignores = !hit.iter().any(|card| holds(card, from_top));
    if float.ignoresMouseEvents() != ignores {
        float.setIgnoresMouseEvents(ignores);
    }
}

fn on_screen(
    event: &NSEvent,
    main_thread: MainThreadMarker,
) -> NSPoint {
    let at = event.locationInWindow();
    event
        .window(main_thread)
        .map_or(at, |window| window.convertPointToScreen(at))
}

fn holds(
    card: &Card,
    (x, y): (f64, f64),
) -> bool {
    let (left, top) = (f64::from(card.x), f64::from(card.y));
    let (width, height) = (f64::from(card.width), f64::from(card.height));
    let inside = x >= left && x < left + width && y >= top && y < top + height;
    let radius = f64::from(card.radius).min(width / 2.0).min(height / 2.0);
    let near_x = x.clamp(left + radius, left + width - radius);
    let near_y = y.clamp(top + radius, top + height - radius);
    inside && (x - near_x).hypot(y - near_y) <= radius
}

#[cfg(test)]
mod tests {
    use super::*;

    const CARD: Card = Card {
        x: 10,
        y: 20,
        width: 40,
        height: 30,
        radius: 8,
    };

    #[test]
    fn a_card_takes_the_pointer_inside_its_rounded_outline_only() {
        let cases = [
            ("its middle", (30.0, 35.0), true),
            ("its straight top edge", (30.0, 20.0), true),
            ("the cut-away top-left corner", (10.5, 20.5), false),
            ("the cut-away bottom-right corner", (49.5, 49.5), false),
            ("just past its right edge", (50.0, 35.0), false),
            ("above it", (30.0, 19.0), false),
        ];
        for (what, at, want) in cases {
            assert_eq!(holds(&CARD, at), want, "{what}");
        }
    }

    #[test]
    fn a_square_card_takes_its_corners() {
        let square = Card { radius: 0, ..CARD };
        assert!(holds(&square, (10.0, 20.0)));
        assert!(holds(&square, (49.5, 49.5)));
    }
}
