use settings::Effect;
use sheet::{Alert, Role};

use crate::phone::panel::question::{YES, question};
use crate::phone::panel::settings::opened::Opened;

pub(super) const ID: &str = "settings-question";

impl Opened {
    pub(super) fn question(&self) -> Option<Alert> {
        let prompt = self.state.prompt()?;
        let message = Some(prompt.message().to_owned());
        let yes = (prompt.confirm().action(), Role::Dangerous);
        Some(Alert {
            message,
            ..question(ID, prompt.title(), yes)
        })
    }

    pub(super) fn decide(
        &mut self,
        button: &str,
    ) -> Option<Effect> {
        if button == YES {
            return self.state.accept_prompt();
        }
        self.state.dismiss_prompt();
        None
    }
}

#[cfg(test)]
mod tests {
    use crate::phone::panel::settings::test_support::{Room, with_a_session};

    #[test]
    fn a_no_does_nothing_and_the_same_question_is_asked_again() {
        let mut room = Room::open(with_a_session());
        room.press("root:active-sessions/open");
        let before = room.times_said();
        for _ in 0..2 {
            room.press("sessions:chat/kill");
            room.answer("no");
        }
        assert_eq!(room.times_said(), before + 2);
        assert_eq!(room.backend.commands(), []);
    }
}
