use crate::session::Row;
use crate::view::menu::row_verb::RowVerb;

impl RowVerb {
    pub fn tooltip(
        self,
        row: &Row,
    ) -> String {
        let name = row.shown_label();
        match self {
            Self::RepoMenu => format!("More actions for {name}"),
            Self::Remove => format!("Remove {name}"),
            Self::Thread => format!("Thread {name}"),
            Self::Retry => format!("Retry {name}"),
            Self::Dismiss => "Dismiss".to_owned(),
        }
    }
}

pub fn off_tooltip(row: &Row) -> Option<String> {
    row.owner_off
        .as_ref()
        .map(|extension| format!("{extension} is off"))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowKind;

    fn user_chat() -> Row {
        Row::new("c", RowKind::Chat, 2, "hi")
    }

    #[test]
    fn an_off_owner_names_itself_in_the_tooltip() {
        let mut row = user_chat();
        assert_eq!(off_tooltip(&row), None);
        row.owner_off = Some("Git".into());
        assert_eq!(off_tooltip(&row).as_deref(), Some("Git is off"));
    }

    #[test]
    fn a_core_verb_is_named_after_its_row() {
        let row = user_chat();
        let cases = [
            (RowVerb::RepoMenu, "More actions for hi"),
            (RowVerb::Remove, "Remove hi"),
            (RowVerb::Thread, "Thread hi"),
            (RowVerb::Retry, "Retry hi"),
            (RowVerb::Dismiss, "Dismiss"),
        ];
        for (verb, expected) in cases {
            assert_eq!(verb.tooltip(&row), expected);
        }
    }
}
