use std::rc::Rc;

use crate::ios::swift::answer::Answer;
use crate::ios::swift::ear::{Ear, ask, tell};

type Ask = extern "C" fn(&Ear, *const u8, usize) -> Answer;
type Tell = extern "C" fn(&Ear, *const u8, usize);

#[repr(C)]
#[derive(Debug)]
pub struct Done {
    pub(super) object: *const Ear,
    pub(super) ask: Ask,
    pub(super) tell: Tell,
}

impl Done {
    pub(super) fn owning(ear: Rc<Ear>) -> Self {
        Self {
            object: Rc::into_raw(ear),
            ask,
            tell,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn swift_gets_the_object_that_listens_and_keeps_it() {
        let ear = Rc::new(Ear::default());
        let done = Done::owning(Rc::clone(&ear));
        assert!(std::ptr::eq(done.object, &raw const *ear));
        assert_eq!(Rc::strong_count(&ear), 2);
    }
}
