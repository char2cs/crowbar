use std::ptr::NonNull;

use block2::RcBlock;
use objc2_app_kit::{NSWorkspace, NSWorkspaceAccessibilityDisplayOptionsDidChangeNotification};
use objc2_foundation::NSNotification;

use crate::intent::motion_preference::MotionPreference;

fn current() -> MotionPreference {
    if NSWorkspace::sharedWorkspace().accessibilityDisplayShouldReduceMotion() {
        return MotionPreference::Reduced;
    }
    MotionPreference::Full
}

#[expect(unsafe_code, reason = "AppKit's notification name and block observer")]
pub fn follow_motion(told: impl Fn(MotionPreference) + Send + 'static) {
    told(current());
    let heard = RcBlock::new(move |_: NonNull<NSNotification>| told(current()));
    let center = NSWorkspace::sharedWorkspace().notificationCenter();
    // SAFETY: AppKit exports this name for the whole run.
    let name = unsafe { NSWorkspaceAccessibilityDisplayOptionsDidChangeNotification };
    // SAFETY: with no queue the block runs on the posting thread, and all it holds is `Send`.
    unsafe { center.addObserverForName_object_queue_usingBlock(Some(name), None, None, &heard) };
}

#[cfg(test)]
mod tests {
    use std::sync::{Arc, Mutex};

    use super::*;

    #[test]
    #[expect(unsafe_code, reason = "posts AppKit's notification by hand")]
    fn the_desktop_is_read_now_and_again_when_its_display_options_change() {
        let heard = Arc::new(Mutex::new(Vec::new()));
        let log = Arc::clone(&heard);
        follow_motion(move |preference| log.lock().unwrap().push(preference));
        assert_eq!(*heard.lock().unwrap(), [current()], "read at once");

        let center = NSWorkspace::sharedWorkspace().notificationCenter();
        // SAFETY: AppKit exports this name for the whole run.
        let name = unsafe { NSWorkspaceAccessibilityDisplayOptionsDidChangeNotification };
        // SAFETY: the notification carries no object.
        unsafe { center.postNotificationName_object(name, None) };

        assert_eq!(
            *heard.lock().unwrap(),
            [current(), current()],
            "and on a change"
        );
    }
}
