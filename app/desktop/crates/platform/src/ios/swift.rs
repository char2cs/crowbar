pub(super) mod answer;
pub(super) mod done;
pub(super) mod ear;
pub(super) mod listener;
pub(super) mod next_turn;
pub(super) mod shell;
pub(super) mod show;

use std::ffi::c_void;
use std::mem::MaybeUninit;
use std::rc::Rc;

use crate::ios::swift::done::Done;
use crate::ios::swift::ear::Ear;
use crate::ios::swift::shell::Shell;
use crate::ios::swift::show::Show;

#[macro_export]
macro_rules! ios_entry {
    ($run:path) => {
        #[unsafe(no_mangle)]
        pub extern "C" fn crowbar_main(
            swift: *mut ::std::ffi::c_void,
            show: $crate::Show,
            done: &mut ::std::mem::MaybeUninit<$crate::Done>,
        ) {
            $crate::start((swift, show), done, $run);
        }
    };
}

pub fn start(
    (swift, show): (*mut c_void, Show),
    done: &mut MaybeUninit<Done>,
    run: impl FnOnce(Shell),
) {
    let ear = Rc::new(Ear::default());
    done.write(Done::owning(Rc::clone(&ear)));
    run(Shell::new((swift, show), ear));
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use super::*;
    use crate::ios::swift::listener::Listener;

    const UNDER: &str = "under?";
    const A_ROW: &str = "a row";

    struct Finger {
        _alive: Rc<()>,
    }

    impl Listener for Finger {
        fn answer(
            &self,
            question: &str,
        ) -> Option<String> {
            (question == UNDER).then(|| A_ROW.to_owned())
        }

        fn hear(
            &self,
            _: &str,
        ) {
        }
    }

    #[expect(unsafe_code, reason = "reads back what Rust showed, as Swift does")]
    extern "C" fn keep(
        shown: *mut c_void,
        bytes: *const u8,
        length: usize,
    ) {
        // SAFETY: the test hands over a live cell and gets it back with the call.
        let shown = unsafe { &*shown.cast::<RefCell<Vec<u8>>>() };
        // SAFETY: `show` hands over that many live bytes.
        shown.replace(unsafe { std::slice::from_raw_parts(bytes, length) }.to_vec());
    }

    #[expect(unsafe_code, reason = "calls back as Swift does")]
    fn ask(
        done: &Done,
        question: &str,
    ) -> String {
        // SAFETY: `start` keeps the object alive while it runs.
        let object = unsafe { &*done.object };
        let answer = (done.call)(object, question.as_ptr(), question.len());
        // SAFETY: an answer lives until the next question.
        let bytes = unsafe { std::slice::from_raw_parts(answer.bytes, answer.length) };
        String::from_utf8(bytes.to_vec()).unwrap()
    }

    #[test]
    #[expect(unsafe_code, reason = "reads what `start` wrote, as Swift does")]
    fn swift_gets_what_rust_shows_and_its_answer_to_a_question() {
        let shown = RefCell::new(Vec::<u8>::new());
        let swift = std::ptr::from_ref(&shown).cast_mut().cast();
        let mut done = MaybeUninit::uninit();
        let answers = RefCell::default();
        let finger = Finger {
            _alive: Rc::default(),
        };
        let done_at = (&raw const done).cast::<Done>();
        start((swift, keep), &mut done, |shell| {
            shell.show("a sheet");
            shell.listen(finger);
            // SAFETY: `start` writes it before it runs this.
            let done = unsafe { &*done_at };
            answers.replace([UNDER, "pressed"].map(|question| ask(done, question)));
        });
        assert_eq!(shown.take(), b"a sheet");
        assert_eq!(answers.take(), [A_ROW.to_owned(), String::new()]);
    }

    #[test]
    #[expect(unsafe_code, reason = "reads what `start` wrote, as Swift does")]
    fn swift_is_still_answered_when_rust_let_go_of_its_shell() {
        let alive = Rc::new(());
        let listener = Finger {
            _alive: Rc::clone(&alive),
        };
        let mut done = MaybeUninit::uninit();
        start((std::ptr::null_mut(), keep), &mut done, |shell| {
            shell.listen(listener);
        });
        assert_eq!(Rc::strong_count(&alive), 2, "the listener is alive");
        // SAFETY: `start` wrote it.
        let done = unsafe { done.assume_init() };
        assert_eq!(ask(&done, UNDER), A_ROW);
    }
}
