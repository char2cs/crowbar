use settings::{Confirm, Record};
use sheet::{Alert, Field, Role};

use crate::phone::panel::question::question;

pub(super) const ID: &str = "host-question";

pub(super) fn renaming(record: &Record) -> Alert {
    let field = Field {
        text: record.title().to_owned(),
        placeholder: None,
    };
    let title = format!("Rename {}", record.title());
    Alert {
        field: Some(field),
        ..question(ID, &title, ("Rename", Role::Main))
    }
}

pub(super) fn confirming(confirm: &Confirm) -> Alert {
    let yes = (confirm.action(), Role::Dangerous);
    Alert {
        message: Some(confirm.message().to_owned()),
        ..question(ID, confirm.title(), yes)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_new_name_starts_with_the_old_one() {
        let asked = renaming(&Record::new("box", "Build box"));
        assert_eq!(asked.title, "Rename Build box");
        assert_eq!(
            asked.field.map(|field| field.text).as_deref(),
            Some("Build box")
        );
    }

    #[test]
    fn what_cannot_be_undone_says_what_it_does() {
        let asked = confirming(&Confirm::new("Revoke Box?", "It forgets us.", "Revoke"));
        assert_eq!(asked.message.as_deref(), Some("It forgets us."));
        let last = asked
            .buttons
            .last()
            .map(|button| (&*button.title, button.role));
        assert_eq!(last, Some(("Revoke", Role::Dangerous)));
    }
}
