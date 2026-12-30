use block2::RcBlock;
#[cfg(target_os = "macos")]
use objc2_foundation::NSDefaultRunLoopMode as TURN;
#[cfg(target_os = "ios")]
use objc2_foundation::NSRunLoopCommonModes as TURN;
use objc2_foundation::{NSArray, NSRunLoop};

#[expect(unsafe_code, reason = "performInModes is unsafe in objc2")]
pub fn on_next_turn(task: impl Fn() + 'static) {
    let block = RcBlock::new(task);
    // SAFETY: Foundation exports this name for the whole run.
    let modes = NSArray::from_slice(&[unsafe { TURN }]);
    // SAFETY: the thread queues on its own run loop, so the block stays on the thread it is from.
    unsafe {
        NSRunLoop::currentRunLoop().performInModes_block(&modes, &block);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use super::*;
    use crate::macos::apple::test_support::take_a_turn;

    #[test]
    fn tasks_run_in_the_next_turn_and_in_their_order() {
        let ran = Rc::new(RefCell::new(Vec::new()));
        for name in ["first", "second"] {
            let seen = Rc::clone(&ran);
            on_next_turn(move || seen.borrow_mut().push(name));
        }
        assert!(ran.borrow().is_empty(), "still in the same turn");
        take_a_turn();
        assert_eq!(*ran.borrow(), ["first", "second"]);
    }
}
