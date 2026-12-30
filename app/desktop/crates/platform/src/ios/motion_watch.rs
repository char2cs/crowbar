use std::ptr::NonNull;

use block2::RcBlock;
use objc2_foundation::{NSNotification, NSNotificationCenter};
use objc2_ui_kit::{
    UIAccessibilityIsReduceMotionEnabled, UIAccessibilityReduceMotionStatusDidChangeNotification,
};

use crate::intent::motion_preference::MotionPreference;

fn current() -> MotionPreference {
    if UIAccessibilityIsReduceMotionEnabled() {
        return MotionPreference::Reduced;
    }
    MotionPreference::Full
}

#[expect(unsafe_code, reason = "UIKit's notification name and block observer")]
pub fn follow_motion(told: impl Fn(MotionPreference) + Send + 'static) {
    told(current());
    let heard = RcBlock::new(move |_: NonNull<NSNotification>| told(current()));
    // SAFETY: UIKit exports this name for the whole run.
    let name = unsafe { UIAccessibilityReduceMotionStatusDidChangeNotification };
    // SAFETY: with no queue the block runs on the posting thread, and all it holds is `Send`.
    unsafe {
        NSNotificationCenter::defaultCenter().addObserverForName_object_queue_usingBlock(
            Some(name),
            None,
            None,
            &heard,
        );
    }
}

#[cfg(test)]
mod tests {
    use std::sync::{Arc, Mutex};

    use super::*;

    #[test]
    #[expect(unsafe_code, reason = "posts UIKit's notification by hand")]
    fn the_phone_is_read_now_and_again_when_its_motion_setting_changes() {
        let heard = Arc::new(Mutex::new(Vec::new()));
        let log = Arc::clone(&heard);
        follow_motion(move |preference| log.lock().unwrap().push(preference));
        assert_eq!(*heard.lock().unwrap(), [current()], "read at once");
        // SAFETY: UIKit exports this name, and the notification carries no object.
        unsafe {
            NSNotificationCenter::defaultCenter().postNotificationName_object(
                UIAccessibilityReduceMotionStatusDidChangeNotification,
                None,
            );
        }
        assert_eq!(*heard.lock().unwrap(), [current(), current()]);
    }
}
