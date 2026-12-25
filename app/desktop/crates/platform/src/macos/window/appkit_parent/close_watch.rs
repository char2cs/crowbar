use std::ptr::NonNull;

use block2::RcBlock;
use objc2::rc::Retained;
use objc2::runtime::{AnyObject, NSObjectProtocol, ProtocolObject};
use objc2_app_kit::{NSWindow, NSWindowWillCloseNotification};
use objc2_foundation::{NSNotification, NSNotificationCenter, NSNotificationName};

#[derive(Debug)]
pub struct CloseWatch(Retained<ProtocolObject<dyn NSObjectProtocol>>);

impl CloseWatch {
    #[must_use]
    pub fn on_close_of(
        window: &NSWindow,
        closing: impl Fn() + 'static,
    ) -> Self {
        // SAFETY: the name is a constant AppKit exports for the life of the process.
        #[expect(unsafe_code, reason = "reads an exported AppKit constant")]
        let name = unsafe { NSWindowWillCloseNotification };
        Self::observe(name, window, closing)
    }

    #[expect(
        unsafe_code,
        reason = "observes an object through the notification centre"
    )]
    fn observe(
        name: &NSNotificationName,
        object: &AnyObject,
        closing: impl Fn() + 'static,
    ) -> Self {
        let told = RcBlock::new(move |_: NonNull<NSNotification>| closing());
        // SAFETY: a window posts on the main thread and, with no queue, the block runs there.
        let token = unsafe {
            NSNotificationCenter::defaultCenter().addObserverForName_object_queue_usingBlock(
                Some(name),
                Some(object),
                None,
                &told,
            )
        };
        Self(token)
    }

    #[expect(unsafe_code, reason = "removes the observer by its token")]
    pub fn stop(&self) {
        // SAFETY: the token is the one the notification centre returned for this observer.
        unsafe { NSNotificationCenter::defaultCenter().removeObserver((*self.0).as_ref()) };
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use objc2::runtime::NSObject;
    use objc2_foundation::NSString;

    use super::*;

    #[expect(unsafe_code, reason = "posts a notification by hand")]
    fn post(
        name: &NSNotificationName,
        object: &AnyObject,
    ) {
        // SAFETY: the object outlives the call and no observer reads a payload.
        unsafe {
            NSNotificationCenter::defaultCenter().postNotificationName_object(name, Some(object));
        }
    }

    #[test]
    fn is_told_of_its_own_object_until_stopped() {
        let name = NSString::from_str("closeWatchTest");
        let (object, other) = (NSObject::new(), NSObject::new());
        let told = Rc::new(Cell::new(0));
        let counted = Rc::clone(&told);
        let watch = CloseWatch::observe(&name, &object, move || counted.set(counted.get() + 1));
        post(&name, &other);
        post(&name, &object);
        watch.stop();
        post(&name, &object);
        assert_eq!(told.get(), 1);
    }
}
