use protocol::{Wish, WishAnswer};
use sheet::Answer;

use crate::phone::swift::alike::alike;

pub fn wish_answer(
    wished: &Wish,
    answer: &Answer,
) -> serde_json::Result<WishAnswer> {
    match answer {
        Answer::Closed { .. } | Answer::MenuClosed { .. } => Ok(WishAnswer::Closed),
        Answer::PickEntry { entry, .. } => Ok(WishAnswer::PickEntry {
            entry: entry.clone(),
        }),
        Answer::PressButton { button, text, .. } => Ok(pressed(wished, button, text.as_deref())),
        other => alike(other),
    }
}

#[must_use]
pub fn is_last(answer: &Answer) -> bool {
    matches!(
        answer,
        Answer::Closed { .. }
            | Answer::MenuClosed { .. }
            | Answer::PickEntry { .. }
            | Answer::PressButton { .. }
    )
}

#[must_use]
pub fn sheet_of(answer: &Answer) -> Option<&str> {
    match answer {
        Answer::Closed { id }
        | Answer::MenuClosed { menu: id }
        | Answer::PickEntry { menu: id, .. }
        | Answer::PressButton { alert: id, .. } => Some(id),
        _ => None,
    }
}

fn pressed(
    wished: &Wish,
    button: &str,
    text: Option<&str>,
) -> WishAnswer {
    match wished {
        Wish::Name(asked) if asked.accept.id == button => WishAnswer::Name {
            text: text.unwrap_or_default().to_owned(),
        },
        Wish::Confirm(asked) if asked.accept.id == button => WishAnswer::Confirmed,
        _ => WishAnswer::Closed,
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    fn asked(kind: &str) -> Wish {
        let entry = |id: &str| json!({ "id": id, "title": id, "role": "plain", "enabled": true });
        let wished = json!({
            "kind": kind, "title": "?", "text": "", "places": [],
            "accept": entry("yes"), "cancel": entry("no")
        });
        serde_json::from_value(wished).expect("a wish")
    }

    fn pressed(
        button: &str,
        text: Option<&str>,
    ) -> Answer {
        Answer::PressButton {
            alert: "w".to_owned(),
            button: button.to_owned(),
            text: text.map(str::to_owned),
        }
    }

    #[test]
    fn a_question_is_over_with_its_answer() {
        let named = WishAnswer::Name {
            text: "new".to_owned(),
        };
        let cases = [
            ("name", pressed("yes", Some("new")), named),
            ("name", pressed("no", Some("new")), WishAnswer::Closed),
            ("confirm", pressed("yes", None), WishAnswer::Confirmed),
            ("confirm", pressed("no", None), WishAnswer::Closed),
            (
                "confirm",
                Answer::MenuClosed { menu: "w".into() },
                WishAnswer::Closed,
            ),
            (
                "places",
                Answer::Closed { id: "w".into() },
                WishAnswer::Closed,
            ),
            (
                "places",
                Answer::PickEntry {
                    menu: "w".into(),
                    entry: "copy".into(),
                },
                WishAnswer::PickEntry {
                    entry: "copy".into(),
                },
            ),
        ];
        for (kind, answer, want) in cases {
            assert_eq!(sheet_of(&answer), Some("w"));
            assert!(is_last(&answer), "{answer:?}");
            assert_eq!(wish_answer(&asked(kind), &answer).ok(), Some(want));
        }
    }

    #[test]
    fn a_choice_in_a_sheet_leaves_it_open() {
        let place = "here".to_owned();
        let picked = Answer::PickPlace {
            place: place.clone(),
        };
        assert_eq!((is_last(&picked), sheet_of(&picked)), (false, None));
        let heard = wish_answer(&asked("places"), &picked).ok();
        assert_eq!(heard, Some(WishAnswer::PickPlace { place }));
        assert!(wish_answer(&asked("places"), &Answer::Return).is_err());
    }
}
