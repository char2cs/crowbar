#![expect(unsafe_code, reason = "replaces methods of a live view")]

use std::cell::RefCell;
use std::ptr;

use objc2::rc::Retained;
use objc2::runtime::{AnyClass, AnyObject, Sel};
use objc2::{
    DefinedClass as _, MainThreadMarker, MainThreadOnly, define_class, ffi, msg_send, sel,
};
use objc2_foundation::{NSObject, NSObjectProtocol, NSSet};
use objc2_ui_kit::{UIEvent, UITouch, UITouchPhase};

use crate::ios::fix::overriding::overriding;
use crate::ios::page::uikit_parent::UikitParent;
use crate::macos::apple::{replace, untyped};

type Touches = NSSet<UITouch>;
type Handler = extern "C-unwind" fn(&AnyObject, Sel, &Touches, Option<&UIEvent>);

static KEY: u8 = 0;

define_class!(
    #[unsafe(super(NSObject))]
    #[thread_kind = MainThreadOnly]
    #[ivars = (RefCell<Vec<Retained<UITouch>>>, Box<dyn Fn(u64)>)]
    struct TouchWatch;

    // SAFETY: NSObjectProtocol has no requirements beyond NSObject's.
    unsafe impl NSObjectProtocol for TouchWatch {}
);

pub fn tell_lost_touches(
    parent: &UikitParent,
    tell: impl Fn(u64) + 'static,
    main_thread: MainThreadMarker,
) {
    let Some(class) = overriding(parent, sel!(touchesBegan:withEvent:)) else {
        return;
    };
    TouchWatch::on(parent, Box::new(tell), main_thread);
    swap(
        class,
        (
            sel!(touchesBegan:withEvent:),
            sel!(crowbarTouchesBegan:withEvent:),
        ),
        began,
    );
    swap(
        class,
        (
            sel!(touchesEnded:withEvent:),
            sel!(crowbarTouchesEnded:withEvent:),
        ),
        ended,
    );
    swap(
        class,
        (
            sel!(touchesCancelled:withEvent:),
            sel!(crowbarTouchesCancelled:withEvent:),
        ),
        cancelled,
    );
}

fn swap(
    class: &AnyClass,
    names: (Sel, Sel),
    with: Handler,
) {
    replace(class, names, untyped(with as *const ()));
}

#[must_use]
pub fn finds_touches(parent: &UikitParent) -> bool {
    overriding(parent, sel!(touchesBegan:withEvent:)).is_some()
}

extern "C-unwind" fn began(
    view: &AnyObject,
    _: Sel,
    touches: &Touches,
    event: Option<&UIEvent>,
) {
    if let Some(watch) = TouchWatch::of(view) {
        tracing::info!("TOUCHLOG view began {:?}", ids(touches));
        watch.begin(touches, event);
    }
    // SAFETY: the kept method is the original, with the same signature.
    unsafe { msg_send![view, crowbarTouchesBegan: touches, withEvent: event] }
}

extern "C-unwind" fn ended(
    view: &AnyObject,
    _: Sel,
    touches: &Touches,
    event: Option<&UIEvent>,
) {
    if let Some(watch) = TouchWatch::of(view) {
        watch.finish(touches);
        tracing::info!("TOUCHLOG view ended {:?}", ids(touches));
    }
    // SAFETY: the kept method is the original, with the same signature.
    unsafe { msg_send![view, crowbarTouchesEnded: touches, withEvent: event] }
}

extern "C-unwind" fn cancelled(
    view: &AnyObject,
    _: Sel,
    touches: &Touches,
    event: Option<&UIEvent>,
) {
    if let Some(watch) = TouchWatch::of(view) {
        watch.finish(touches);
        tracing::info!("TOUCHLOG view cancelled {:?}", ids(touches));
    }
    // SAFETY: the kept method is the original, with the same signature.
    unsafe { msg_send![view, crowbarTouchesCancelled: touches, withEvent: event] }
}

fn ids(touches: &Touches) -> Vec<String> {
    let ids = touches.iter().map(|touch| Retained::as_ptr(&touch).addr());
    ids.map(|id| format!("{id:x}")).collect()
}

fn is_over(
    touch: &UITouch,
    event: Option<&UIEvent>,
) -> bool {
    let phase = touch.phase();
    let living = event.and_then(UIEvent::allTouches);
    phase == UITouchPhase::Ended
        || phase == UITouchPhase::Cancelled
        || living.is_some_and(|living| !living.containsObject(touch))
}

impl TouchWatch {
    fn on(
        parent: &UikitParent,
        tell: Box<dyn Fn(u64)>,
        main_thread: MainThreadMarker,
    ) {
        let this = Self::alloc(main_thread).set_ivars((RefCell::default(), tell));
        // SAFETY: `init` is NSObject's designated initializer.
        let this: Retained<Self> = unsafe { msg_send![super(this), init] };
        let view: &AnyObject = parent.view();
        // SAFETY: both objects live, and the view retains the watch.
        unsafe {
            ffi::objc_setAssociatedObject(
                ptr::from_ref(view).cast_mut(),
                ptr::from_ref(&KEY).cast(),
                Retained::as_ptr(&this).cast_mut().cast(),
                ffi::OBJC_ASSOCIATION_RETAIN_NONATOMIC,
            );
        }
    }

    fn of(view: &AnyObject) -> Option<Retained<Self>> {
        // SAFETY: the view lives, and the key is never written through.
        let watch = unsafe { ffi::objc_getAssociatedObject(view, ptr::from_ref(&KEY).cast()) };
        // SAFETY: only `on` stores under this key, and it stores a watch.
        unsafe { Retained::retain(watch.cast_mut().cast()) }
    }

    fn begin(
        &self,
        touches: &Touches,
        event: Option<&UIEvent>,
    ) {
        let (held, tell) = self.ivars();
        let is_lost =
            |touch: &Retained<UITouch>| touches.containsObject(touch) || is_over(touch, event);
        let (lost, held_on): (Vec<_>, Vec<_>) = held.take().into_iter().partition(is_lost);
        held.replace(held_on.into_iter().chain(touches).collect());
        for touch in lost {
            let id = Retained::as_ptr(&touch).addr();
            tracing::info!("TOUCHLOG LOST {id:x} phase={}", touch.phase().0);
            tell(Retained::as_ptr(&touch).addr() as u64);
        }
    }

    fn finish(
        &self,
        touches: &Touches,
    ) {
        let (held, _) = self.ivars();
        held.borrow_mut()
            .retain(|touch| !touches.containsObject(touch));
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use objc2::Message as _;
    use objc2::runtime::MessageReceiver as _;
    use objc2_ui_kit::UIView;

    use super::*;
    use crate::ios::page::test_support::parentless;

    type Log = Rc<RefCell<Vec<&'static str>>>;
    type Case = (UITouchPhase, usize, &'static [&'static str]);

    define_class!(
        #[unsafe(super(UIView))]
        #[thread_kind = MainThreadOnly]
        #[ivars = Log]
        struct TouchedView;

        impl TouchedView {
            #[unsafe(method(touchesBegan:withEvent:))]
            fn began(
                &self,
                _: &Touches,
                _: Option<&UIEvent>,
            ) {
                self.ivars().borrow_mut().push("began");
            }

            #[unsafe(method(touchesEnded:withEvent:))]
            fn ended(
                &self,
                _: &Touches,
                _: Option<&UIEvent>,
            ) {
                self.ivars().borrow_mut().push("ended");
            }

            #[unsafe(method(touchesCancelled:withEvent:))]
            fn cancelled(
                &self,
                _: &Touches,
                _: Option<&UIEvent>,
            ) {
                self.ivars().borrow_mut().push("cancelled");
            }
        }
    );

    define_class!(
        #[unsafe(super(UITouch))]
        #[thread_kind = MainThreadOnly]
        #[ivars = Cell<UITouchPhase>]
        struct Finger;

        impl Finger {
            #[unsafe(method(phase))]
            fn phase_now(&self) -> UITouchPhase {
                self.ivars().get()
            }
        }
    );

    define_class!(
        #[unsafe(super(UIEvent))]
        #[thread_kind = MainThreadOnly]
        #[ivars = Retained<Touches>]
        struct Moment;

        impl Moment {
            #[unsafe(method_id(allTouches))]
            fn fingers(&self) -> Option<Retained<Touches>> {
                Some(self.ivars().clone())
            }
        }
    );

    fn finger(main_thread: MainThreadMarker) -> Retained<Finger> {
        let finger = Finger::alloc(main_thread).set_ivars(Cell::new(UITouchPhase::Began));
        // SAFETY: `init` is the superclass's own initializer.
        unsafe { msg_send![super(finger), init] }
    }

    fn set(fingers: &[&Finger]) -> Retained<Touches> {
        let touches: Vec<Retained<UITouch>> = fingers
            .iter()
            .map(|finger| finger.retain().into_super())
            .collect();
        NSSet::from_retained_slice(&touches)
    }

    fn moment(
        fingers: &[&Finger],
        main_thread: MainThreadMarker,
    ) -> Retained<Moment> {
        let moment = Moment::alloc(main_thread).set_ivars(set(fingers));
        // SAFETY: `init` is the superclass's own initializer.
        unsafe { msg_send![super(moment), init] }
    }

    fn touched() -> (UikitParent, Log, MainThreadMarker) {
        let (_, main_thread) = parentless();
        let log = Log::default();
        let view = TouchedView::alloc(main_thread).set_ivars(Rc::clone(&log));
        // SAFETY: `init` is the superclass's own initializer.
        let view: Retained<TouchedView> = unsafe { msg_send![super(view), init] };
        let parent = UikitParent::of(view.into_super());
        assert!(finds_touches(&parent));
        let told = Rc::clone(&log);
        tell_lost_touches(
            &parent,
            move |_| told.borrow_mut().push("lost"),
            main_thread,
        );
        (parent, log, main_thread)
    }

    fn land(
        parent: &UikitParent,
        finger: &Finger,
        event: &Moment,
    ) {
        // SAFETY: the view's own method, with live objects.
        unsafe { msg_send![parent.view(), touchesBegan: &*set(&[finger]), withEvent: event] }
    }

    #[test]
    fn a_finger_that_is_gone_is_told_before_the_next_one_lands() {
        const CASES: [Case; 4] = [
            (UITouchPhase::Ended, 0, &["began", "lost", "began"]),
            (UITouchPhase::Cancelled, 0, &["began", "lost", "began"]),
            (UITouchPhase::Moved, 1, &["began", "lost", "began"]),
            (UITouchPhase::Stationary, 0, &["began", "began"]),
        ];
        for (phase, from, want) in CASES {
            let (parent, log, main_thread) = touched();
            let (first, second) = (finger(main_thread), finger(main_thread));
            land(&parent, &first, &moment(&[&first], main_thread));
            first.ivars().set(phase);
            let living = &[&*first, &*second][from..];
            land(&parent, &second, &moment(living, main_thread));
            assert_eq!(*log.borrow(), want, "{phase:?}");
        }
    }

    #[test]
    fn a_finger_that_ended_or_was_cancelled_is_never_lost() {
        for (way, want) in [
            (sel!(touchesEnded:withEvent:), "ended"),
            (sel!(touchesCancelled:withEvent:), "cancelled"),
        ] {
            let (parent, log, main_thread) = touched();
            let finger = finger(main_thread);
            let event = moment(&[&finger], main_thread);
            land(&parent, &finger, &event);
            let view: &AnyObject = parent.view();
            // SAFETY: both methods take a set of touches and an event, and answer nothing.
            let () = unsafe { view.send_message(way, (&*set(&[&finger]), &*event)) };
            land(&parent, &finger, &event);
            assert_eq!(*log.borrow(), ["began", want, "began"]);
        }
    }

    #[test]
    fn a_finger_that_lands_again_unended_was_lost() {
        let (parent, log, main_thread) = touched();
        let finger = finger(main_thread);
        let event = moment(&[&finger], main_thread);
        land(&parent, &finger, &event);
        land(&parent, &finger, &event);
        assert_eq!(*log.borrow(), ["began", "lost", "began"]);
    }
}
