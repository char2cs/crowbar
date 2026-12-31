use settings::{Effect, RecordCommand};
use sheet::{Alert, Field, Role};

use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::opened::Opened;

pub(super) const ID: &str = "settings-question";
const YES: &str = "yes";
const NO: &str = "no";

impl Opened {
    pub(super) fn question(&self) -> Option<Alert> {
        if let Some((_, before)) = &self.renamed {
            return Some(renaming(before));
        }
        let prompt = self.state.prompt()?;
        let message = Some(prompt.message().to_owned());
        let yes = (prompt.confirm().action(), Role::Dangerous);
        Some(alert((prompt.title(), message), yes))
    }

    pub(super) fn decide(
        &mut self,
        button: &str,
        text: Option<&str>,
    ) -> Option<Effect> {
        let renamed = self.renamed.take();
        if button != YES {
            self.state.dismiss_prompt();
            return None;
        }
        let Some((name, _)) = renamed else {
            return self.state.accept_prompt();
        };
        let to = text?.to_owned();
        Some(name.told(RecordCommand::Rename { to }))
    }
}

fn renaming(before: &str) -> Alert {
    let field = Field {
        text: before.to_owned(),
        placeholder: None,
    };
    let title = format!("Rename {before}");
    Alert {
        field: Some(field),
        ..alert((&title, None), ("Rename", Role::Main))
    }
}

fn alert(
    (title, message): (&str, Option<String>),
    (yes, role): (&str, Role),
) -> Alert {
    let answers = [(NO, "Cancel", Role::Cancel), (YES, yes, role)];
    let buttons = answers.map(|(id, title, role)| piece::button((id.to_owned(), title), role));
    Alert {
        id: ID.to_owned(),
        title: title.to_owned(),
        message,
        field: None,
        buttons: buttons.into(),
    }
}

#[cfg(test)]
mod tests {
    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn a_no_does_nothing_and_the_same_question_is_asked_again() {
        for action in ["revoke", "rename"] {
            let mut room = Room::open(backend());
            room.press("root:host/open");
            let before = room.times_said();
            let id = format!("hosts:box/{action}");
            room.press(&id);
            room.answer("no", None);
            room.press(&id);
            room.answer("no", None);
            assert_eq!(room.times_said(), before + 2, "{action}");
            assert_eq!(room.backend.commands(), [], "{action}");
        }
    }
}
