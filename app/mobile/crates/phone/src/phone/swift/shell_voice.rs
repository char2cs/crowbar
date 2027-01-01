use platform::KeyboardKind;
use sheet::Request;
use ui::Appearance;

use crate::phone::swift::voice::Voice;

#[derive(Debug)]
pub struct ShellVoice<Show, Bar, Keyboard> {
    pub show: Show,
    pub bar: Bar,
    pub keyboard: Keyboard,
}

impl<Show: Fn(&str), Bar: Fn(Appearance), Keyboard: Fn(KeyboardKind)> Voice
    for ShellVoice<Show, Bar, Keyboard>
{
    fn say(
        &self,
        request: &Request,
    ) {
        match request.to_json() {
            Ok(message) => {
                let kind: String = message.chars().take(60).collect();
                tracing::info!("TOUCHLOG say in {kind}");
                (self.show)(&message);
                tracing::info!("TOUCHLOG say out");
            },
            Err(error) => tracing::error!(%error, "a message for Swift could not be written"),
        }
    }

    fn put_the_bar_on(
        &self,
        ground: Appearance,
    ) {
        (self.bar)(ground);
    }

    fn choose_keyboard(
        &self,
        kind: KeyboardKind,
    ) {
        (self.keyboard)(kind);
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
        let chosen = Cell::new(None);
        let keyboard = |kind| chosen.set(Some(kind));
        let voice = ShellVoice {
            show,
            bar,
            keyboard,
        };
        voice.choose_keyboard(KeyboardKind::Digits);
        assert_eq!(chosen.get(), Some(KeyboardKind::Digits));
        voice.say(&Request::HideNewThread);
        voice.put_the_bar_on(Appearance::Dark);
        assert_eq!(ground.get(), Some(Appearance::Dark));
        assert_eq!(*shown.borrow(), [r#"{"kind":"hideNewThread"}"#]);
    }
}
