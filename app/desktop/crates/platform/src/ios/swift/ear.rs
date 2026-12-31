use std::cell::RefCell;
use std::rc::Rc;

use crate::ios::swift::answer::Answer;
use crate::ios::swift::listener::Listener;
use crate::macos::apple::on_next_turn;

#[derive(Default)]
pub(crate) struct Ear {
    listener: RefCell<Option<Rc<dyn Listener>>>,
    answer: RefCell<String>,
    early: RefCell<Vec<String>>,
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
        for message in self.early.take() {
            self.told(message);
        }
    }

    fn asked(
        &self,
        question: &str,
    ) -> Answer {
        let listener = self.listener.borrow().clone();
        let Some(answer) = listener.and_then(|listener| listener.answer(question)) else {
            return Answer::none();
        };
        self.answer.replace(answer);
        Answer::of(&self.answer.borrow())
    }

    fn told(
        &self,
        message: String,
    ) {
        let Some(listener) = self.listener.borrow().clone() else {
            self.early.borrow_mut().push(message);
            return;
        };
        on_next_turn(move || listener.hear(&message));
    }
}

pub(super) extern "C" fn ask(
    ear: &Ear,
    bytes: *const u8,
    length: usize,
) -> Answer {
    text(bytes, length).map_or_else(Answer::none, |question| ear.asked(&question))
}

pub(super) extern "C" fn tell(
    ear: &Ear,
    bytes: *const u8,
    length: usize,
) {
    if let Some(message) = text(bytes, length) {
        ear.told(message);
    }
}

#[expect(unsafe_code, reason = "reads the bytes Swift hands over")]
fn text(
    bytes: *const u8,
    length: usize,
) -> Option<String> {
    if bytes.is_null() {
        return None;
    }
    // SAFETY: Swift hands over that many bytes and keeps them until the call returns.
    let text = std::str::from_utf8(unsafe { std::slice::from_raw_parts(bytes, length) });
    text.inspect_err(|error| tracing::warn!(%error, "Swift sent a message that is not text"))
        .ok()
        .map(str::to_owned)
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
            question: &str,
        ) -> Option<String> {
            Some(format!("{question}!"))
        }

        fn hear(
            &self,
            message: &str,
        ) {
            self.0.borrow_mut().push(message.to_owned());
        }
    }

    #[test]
    fn a_message_waits_for_a_listener_and_the_next_turn_and_keeps_its_place() {
        let (ear, heard) = (Ear::default(), Rc::new(Heard::default()));
        let tell = |bytes: &[u8]| tell(&ear, bytes.as_ptr(), bytes.len());
        tell(b"too early");
        ear.listen(Rc::new(Rc::clone(&heard)));
        for message in [b"first".as_slice(), b"\xff", b"second"] {
            tell(message);
        }
        assert!(heard.0.borrow().is_empty(), "still in the same turn");
        take_a_turn();
        assert_eq!(*heard.0.borrow(), ["too early", "first", "second"]);
    }

    #[test]
    fn a_question_is_answered_at_once_and_heard_by_nobody() {
        let (ear, heard) = (Ear::default(), Rc::new(Heard::default()));
        let ask = |bytes: &[u8]| ask(&ear, bytes.as_ptr(), bytes.len()).length;
        assert_eq!(ask(b"too early"), 0);
        ear.listen(Rc::new(Rc::clone(&heard)));
        assert_eq!([ask(b"where"), ask(b"\xff")], [6, 0]);
        take_a_turn();
        assert!(heard.0.borrow().is_empty());
    }
}
