use block2::RcBlock;
use objc2_foundation::{NSArray, NSRunLoop, NSRunLoopCommonModes};

#[expect(unsafe_code, reason = "performInModes is unsafe in objc2")]
pub(super) fn on_next_turn(task: impl Fn() + 'static) {
    let block = RcBlock::new(task);
    // SAFETY: Foundation exports this name for the whole run.
    let modes = NSArray::from_slice(&[unsafe { NSRunLoopCommonModes }]);
    // SAFETY: Swift calls on the main thread only, so the block stays on the thread it is from.
    unsafe {
        NSRunLoop::mainRunLoop().performInModes_block(&modes, &block);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use super::*;

    #[test]
    fn a_task_never_runs_in_the_turn_that_asked_for_it() {
        let ran = Rc::new(Cell::new(false));
        let seen = Rc::clone(&ran);
        on_next_turn(move || seen.set(true));
        assert!(!ran.get());
    }
}
