use std::ffi::c_void;
use std::rc::Rc;

use crate::ios::swift::ear::Ear;
use crate::ios::swift::listener::Listener;
use crate::ios::swift::show::Show;

#[derive(Debug, Clone)]
pub struct Shell {
    swift: *mut c_void,
    show: Show,
    ear: Rc<Ear>,
}

impl Shell {
    pub(super) fn new(
        (swift, show): (*mut c_void, Show),
        ear: Rc<Ear>,
    ) -> Self {
        Self { swift, show, ear }
    }

    pub fn show(
        &self,
        message: &str,
    ) {
        (self.show)(self.swift, message.as_ptr(), message.len());
    }

    pub fn listen(
        &self,
        listener: impl Listener + 'static,
    ) {
        self.ear.listen(Rc::new(listener));
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;

    use super::*;

    #[expect(unsafe_code, reason = "reads its own object back, as Swift does")]
    extern "C" fn count(
        swift: *mut c_void,
        _: *const u8,
        length: usize,
    ) {
        // SAFETY: the test hands over a live cell and gets it back with the call.
        unsafe { &*swift.cast::<Cell<usize>>() }.set(length);
    }

    #[test]
    fn a_message_reaches_swift_with_swift_s_own_object() {
        let length = Cell::new(0_usize);
        let swift = std::ptr::from_ref(&length).cast_mut().cast();
        Shell::new((swift, count), Rc::default()).show("menu");
        assert_eq!(length.get(), 4);
    }
}
