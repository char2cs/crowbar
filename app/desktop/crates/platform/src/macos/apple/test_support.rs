use objc2_foundation::{NSDate, NSDefaultRunLoopMode, NSRunLoop};

#[expect(unsafe_code, reason = "names the run loop's mode")]
pub(crate) fn take_a_turn() {
    // SAFETY: Foundation exports this name for the whole run.
    let mode = unsafe { NSDefaultRunLoopMode };
    NSRunLoop::currentRunLoop().runMode_beforeDate(mode, &NSDate::now());
}
