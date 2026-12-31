use sheet::Request;
use ui::Appearance;

use crate::phone::swift::voice::Voice;

#[derive(Debug)]
pub struct ShellVoice<Show, Bar> {
    pub show: Show,
    pub bar: Bar,
}

impl<Show: Fn(&str), Bar: Fn(Appearance)> Voice for ShellVoice<Show, Bar> {
    fn say(
        &self,
        request: &Request,
    ) {
        match request.to_json() {
            Ok(message) => (self.show)(&message),
            Err(error) => tracing::error!(%error, "a message for Swift could not be written"),
        }
    }

    fn put_the_bar_on(
        &self,
        ground: Appearance,
    ) {
        (self.bar)(ground);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::{Cell, RefCell};

    use super::*;

    #[test]
    fn swift_hears_the_message_as_text() {
        let shown = RefCell::new(Vec::new());
        let show = |message: &str| shown.borrow_mut().push(message.to_owned());
        let ground = Cell::new(None);
        let bar = |found| ground.set(Some(found));
        let voice = ShellVoice { show, bar };
        voice.say(&Request::HideNewThread);
        voice.put_the_bar_on(Appearance::Dark);
        assert_eq!(ground.get(), Some(Appearance::Dark));
        assert_eq!(*shown.borrow(), [r#"{"kind":"hideNewThread"}"#]);
    }
}
