use sheet::{Alert, Role};

use crate::phone::panel::piece;

pub(super) const YES: &str = "yes";
const NO: &str = "no";

pub(super) fn question(
    id: &str,
    title: &str,
    (yes, role): (&str, Role),
) -> Alert {
    let answers = [(NO, "Cancel", Role::Cancel), (YES, yes, role)];
    let buttons = answers.map(|(id, title, role)| piece::button((id.to_owned(), title), role));
    Alert {
        id: id.to_owned(),
        title: title.to_owned(),
        message: None,
        field: None,
        buttons: buttons.into(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_question_can_always_be_cancelled() {
        let asked = question("q", "Sure?", ("Go", Role::Dangerous));
        let buttons = asked.buttons.iter();
        let told: Vec<_> = buttons
            .map(|button| (&*button.title, button.role))
            .collect();
        assert_eq!(told, [("Cancel", Role::Cancel), ("Go", Role::Dangerous)]);
    }
}
