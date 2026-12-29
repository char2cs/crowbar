use settings::{Card, Line, PermissionSheet, Review};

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

    pub(super) fn of_review(review: &Review) -> Self {
        let identity = Line::plain(review.identity().join("\n"));
        let sections = review.sections().into_iter();
        let items = sections.flat_map(|section| {
            let items = section.items.into_iter();
            items.map(move |item| ShownRow::of_item(section.heading, item))
        });
        Self {
            title: review.question(),
            rows: std::iter::once(ShownRow::of_line(&identity))
                .chain(items)
                .collect(),
        }
    }
}

#[cfg(test)]
mod tests {
    use settings::{Fact, ReviewAdd, ReviewAsk, ReviewPurpose};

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

    fn two_tabs() -> ReviewAdd {
        ReviewAdd {
            kind: "Tabs",
            names: vec!["Board".to_owned(), "Task".to_owned()],
        }
    }

    fn run_git() -> ReviewAsk {
        ReviewAsk {
            label: "Run git".to_owned(),
            sentence: "It wants to.".to_owned(),
        }
    }

    #[test]
    fn a_review_reads_as_whose_it_is_then_each_item_under_its_heading() {
        let review = Review {
            purpose: ReviewPurpose::TurnOn,
            name: "Workflows".to_owned(),
            version: "0.9.0".to_owned(),
            author: "Ada".to_owned(),
            host: Some("build-box".to_owned()),
            adds: vec![two_tabs()],
            asks: vec![run_git()],
            tools: Vec::new(),
            commands: Vec::new(),
        };
        let shown = ShownGroup::of_review(&review);
        let rows = shown.rows.iter();
        let rows: Vec<(&str, &str, &str)> = rows
            .map(|row| (row.key.as_str(), row.label.as_str(), row.value.as_str()))
            .collect();
        assert_eq!(shown.title, "Turn on Workflows?");
        assert_eq!(
            rows,
            [
                ("", "", "0.9.0 · Ada\nOn build-box"),
                ("Asks for", "Run git", "It wants to."),
                ("Adds", "Tabs", "Board, Task"),
            ]
        );
    }
}
