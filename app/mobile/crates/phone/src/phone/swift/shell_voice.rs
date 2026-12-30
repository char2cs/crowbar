use sheet::Request;

use crate::phone::swift::voice::Voice;

#[derive(Debug)]
pub struct ShellVoice<Show> {
    pub show: Show,
}

impl<Show: Fn(&str)> Voice for ShellVoice<Show> {
    fn say(
        &self,
        request: &Request,
    ) {
        match request.to_json() {
            Ok(message) => (self.show)(&message),
            Err(error) => tracing::error!(%error, "a message for Swift could not be written"),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use super::*;

    #[test]
    fn swift_hears_the_message_as_text() {
        let shown = RefCell::new(Vec::new());
        let show = |message: &str| shown.borrow_mut().push(message.to_owned());
        ShellVoice { show }.say(&Request::HideNewThread);
        assert_eq!(*shown.borrow(), [r#"{"kind":"hideNewThread"}"#]);
    }
}
