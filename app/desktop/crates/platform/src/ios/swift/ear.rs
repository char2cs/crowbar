use std::cell::RefCell;
use std::rc::Rc;

use crate::ios::swift::answer::Answer;
use crate::ios::swift::listener::Listener;
use crate::macos::apple::on_next_turn;

#[derive(Default)]
pub(crate) struct Ear {
    listener: RefCell<Option<Rc<dyn Listener>>>,
    answer: RefCell<String>,
}

impl std::fmt::Debug for Ear {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("Ear").finish_non_exhaustive()
    }
}

impl Ear {
    pub(super) fn listen(
        &self,
        listener: Rc<dyn Listener>,
    ) {
        self.listener.replace(Some(listener));
    }

    fn told(
        &self,
        text: &str,
    ) -> Answer {
        let Some(listener) = self.listener.borrow().clone() else {
            return Answer::none();
        };
        if let Some(answer) = listener.answer(text) {
            self.answer.replace(answer);
            return Answer::of(&self.answer.borrow());
        }
        let text = text.to_owned();
        on_next_turn(move || listener.hear(&text));
        Answer::none()
    }
}

#[expect(unsafe_code, reason = "reads the bytes Swift hands over")]
pub(super) extern "C" fn done(
    ear: &Ear,
    bytes: *const u8,
    length: usize,
) -> Answer {
    if bytes.is_null() {
        return Answer::none();
    }
    // SAFETY: Swift hands over that many bytes and keeps them until this returns.
    let text = std::str::from_utf8(unsafe { std::slice::from_raw_parts(bytes, length) });
    match text {
        Ok(text) => ear.told(text),
        Err(error) => {
            tracing::warn!(%error, "Swift sent a message that is not text");
            Answer::none()
        },
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::macos::apple::test_support::take_a_turn;

    #[derive(Default)]
    struct Heard(RefCell<Vec<String>>);

    impl Listener for Rc<Heard> {
        fn answer(
            &self,
            _: &str,
        ) -> Option<String> {
            None
        }

        fn hear(
            &self,
            message: &str,
        ) {
            self.0.borrow_mut().push(message.to_owned());
        }
    }

    fn tell(
        ear: &Ear,
        bytes: &[u8],
    ) -> usize {
        done(ear, bytes.as_ptr(), bytes.len()).length
    }

    #[test]
    fn a_message_waits_for_the_next_turn_and_keeps_its_place() {
        let (ear, heard) = (Ear::default(), Rc::new(Heard::default()));
        assert_eq!(tell(&ear, b"too early"), 0);
        ear.listen(Rc::new(Rc::clone(&heard)));
        for message in [b"first".as_slice(), b"\xff", b"second"] {
            assert_eq!(tell(&ear, message), 0);
        }
        assert!(heard.0.borrow().is_empty(), "still in the same turn");
        take_a_turn();
        assert_eq!(*heard.0.borrow(), ["first", "second"]);
    }
}
