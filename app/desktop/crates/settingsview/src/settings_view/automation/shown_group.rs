use settings::{Card, PermissionSheet};

use crate::settings_view::automation::ShownRow;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ShownGroup {
    pub title: String,
    pub rows: Vec<ShownRow>,
}

impl ShownGroup {
    pub(super) fn of_card(card: &Card) -> Self {
        let facts = card.facts().iter().map(ShownRow::of_fact);
        let lines = card.lines().iter().map(ShownRow::of_line);
        Self {
            title: card.title().to_owned(),
            rows: facts.chain(lines).collect(),
        }
    }

    pub(super) fn of_permissions(sheet: &PermissionSheet) -> Self {
        Self {
            title: format!("{} permissions", sheet.name),
            rows: sheet
                .permissions
                .iter()
                .flat_map(ShownRow::of_record)
                .collect(),
        }
    }
}

#[cfg(test)]
mod tests {
    use settings::{Fact, Line};

    use super::*;

    #[test]
    fn a_card_reads_as_its_facts_with_their_notes_then_its_lines() {
        let missing = Fact::new("GitLab CLI", Line::plain("Not installed"))
            .note(Line::plain("Adds GitLab features."));
        let card = Card::new("Programs")
            .fact(missing)
            .line(Line::plain("2 repositories"));
        let shown = ShownGroup::of_card(&card);
        let rows: Vec<(&str, &str)> = shown
            .rows
            .iter()
            .map(|row| (row.label.as_str(), row.value.as_str()))
            .collect();
        assert_eq!(shown.title, "Programs");
        assert_eq!(
            rows,
            [
                ("GitLab CLI", "Not installed\nAdds GitLab features."),
                ("", "2 repositories"),
            ]
        );
    }
}
