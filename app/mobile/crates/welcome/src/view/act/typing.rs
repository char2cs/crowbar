use gpui::{Context, Entity};
use store::normalized_endpoint;
use transport::{Error, probe_fingerprint};
use ui::{TextInput, TextInputEvent};

use crate::journey::step::Step;
use crate::meeting::computer::Computer;
use crate::meeting::introduction::Introduction;
use crate::meeting::trouble::Trouble;
use crate::view::View;

pub(crate) const DIGITS: usize = 6;

impl View {
    pub(in crate::view) fn hear_address(
        &mut self,
        _: Entity<TextInput>,
        event: &TextInputEvent,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            TextInputEvent::Submitted => self.ask_at_address(cx),
            TextInputEvent::Changed(_) if self.journey.step() == Step::Address => {
                self.meeting.part();
            },
            _ => return,
        }
        cx.notify();
    }

    pub(in crate::view) fn has_address(
        &self,
        cx: &Context<'_, Self>,
    ) -> bool {
        !self.address.read(cx).text().trim().is_empty()
    }

    pub(in crate::view) fn ask_at_address(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let is_here = self.journey.step() == Step::Address && self.has_address(cx);
        if !is_here || self.meeting.is_busy() {
            return;
        }
        let endpoint = match normalized_endpoint(self.address.read(cx).text()) {
            Ok(endpoint) => endpoint,
            Err(mistake) => return self.meeting.fail(Trouble::Mistyped(mistake)),
        };
        self.know(endpoint.clone(), String::new());
        let ask = async move { probe_fingerprint(&endpoint).await };
        self.send(ask, Self::hear_fingerprint, cx);
    }

    fn know(
        &mut self,
        endpoint: String,
        fingerprint: String,
    ) {
        self.meeting.computer = Some(Computer::known_by(Introduction::Address {
            endpoint,
            fingerprint,
        }));
    }

    fn hear_fingerprint(
        &mut self,
        told: Result<String, Error>,
        cx: &mut Context<'_, Self>,
    ) {
        let endpoint = normalized_endpoint(self.address.read(cx).text());
        match (told, endpoint) {
            (Ok(fingerprint), Ok(endpoint)) => {
                self.know(endpoint, fingerprint);
                self.go_to(Step::Print, cx);
            },
            (_, Err(mistake)) => self.meeting.fail(Trouble::Mistyped(mistake)),
            (Err(error), _) => {
                tracing::warn!(%error, "asking a computer for its fingerprint failed");
                self.meeting.fail(Trouble::of(&error));
            },
        }
    }

    pub(in crate::view) fn hear_code(
        &mut self,
        _: Entity<TextInput>,
        event: &TextInputEvent,
        cx: &mut Context<'_, Self>,
    ) {
        let TextInputEvent::Changed(typed) = event else {
            return;
        };
        if self.meeting.is_busy() || self.journey.step() != Step::Code {
            let handed_in = self.handed_in.clone();
            return self.set_code(&handed_in, cx);
        }
        let digits = typed.chars().filter(char::is_ascii_digit).take(DIGITS);
        let digits: String = digits.collect();
        self.set_code(&digits, cx);
        self.meeting.calm_down();
        self.handed_in = digits;
        if self.handed_in.len() == DIGITS {
            self.join(cx);
        }
        cx.notify();
    }

    fn set_code(
        &self,
        digits: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.code.update(cx, |code, cx| code.set_text(digits, cx));
    }

    pub(in crate::view) fn clear_code(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.handed_in.clear();
        self.set_code("", cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::journey::step::Step;
    use crate::view::test_support::opened::Opened;

    #[gpui::test]
    fn what_is_not_an_address_is_said_and_forgotten_with_the_next_letter(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        assert!(!opened.is_enabled("continue"), "nothing is typed");
        let cases = [
            (
                "studio mac",
                "That isn\u{2019}t an address. It looks like studio-mac.local.",
            ),
            ("studio:99999", "A port is a number from 1 to 65535."),
        ];
        for (typed, wanted) in cases {
            opened.write_address(typed);
            opened.press("continue");
            assert_eq!(opened.label_of("note"), wanted);
            opened.write("x");
            assert!(opened.label_of("note").starts_with("The address is shown"));
        }
    }
}
