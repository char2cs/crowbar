use std::rc::Rc;

use crate::ios::swift::answer::Answer;
use crate::ios::swift::ear::{Ear, done};

type Call = extern "C" fn(&Ear, *const u8, usize) -> Answer;

#[repr(C)]
#[derive(Debug)]
pub struct Done {
    pub(super) object: *const Ear,
    pub(super) call: Call,
}

impl Done {
    pub(super) fn of(ear: &Rc<Ear>) -> Self {
        Self {
            object: Rc::as_ptr(ear),
            call: done,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn swift_gets_the_object_that_listens() {
        let ear = Rc::new(Ear::default());
        assert!(std::ptr::eq(Done::of(&ear).object, &raw const *ear));
    }
}
