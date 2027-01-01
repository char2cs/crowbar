use std::mem::discriminant;

use terminal::ClientMessage;

use crate::daemon::stream::unsaid::reach::Reach;

#[derive(Debug, Default)]
pub(super) struct Held {
    pub(super) messages: Vec<ClientMessage>,
    pub(super) sent: usize,
    pub(super) reach: Reach,
}

impl Held {
    pub(super) fn keep(
        &mut self,
        message: ClientMessage,
    ) {
        if self.reach != Reach::Away || !is_typed(&message) {
            self.messages.push(message);
        }
    }

    pub(super) fn forget_what_arrived(&mut self) {
        if self.reach == Reach::Heard {
            self.messages.drain(..self.sent);
            self.sent = 0;
        }
    }

    pub(super) fn only_the_last_of_each_kind(&mut self) {
        let mut kinds = Vec::new();
        self.messages.reverse();
        self.messages.retain(|message| {
            let kind = discriminant(message);
            let is_first = !kinds.contains(&kind);
            kinds.push(kind);
            is_first && !is_typed(message)
        });
        self.messages.reverse();
    }
}

pub(super) fn is_typed(message: &ClientMessage) -> bool {
    matches!(message, ClientMessage::Input(_))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn theme(background: &str) -> ClientMessage {
        ClientMessage::Theme {
            background: background.into(),
            foreground: "#ffffff".into(),
            dark: true,
        }
    }

    #[test]
    fn of_many_sizes_and_themes_the_last_ones_wait() {
        let size = |columns| ClientMessage::Resize { columns, rows: 20 };
        let mut held = Held::default();
        let typed = ClientMessage::Input("l".into());
        for message in [size(40), theme("#000000"), typed, size(50), size(60)] {
            held.keep(message);
        }
        held.only_the_last_of_each_kind();
        assert_eq!(held.messages, [theme("#000000"), size(60)]);
    }
}
