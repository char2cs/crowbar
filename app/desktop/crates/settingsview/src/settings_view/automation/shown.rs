use settings::{Block, Page, RecordBackend, Records, ShortcutGroup, State, TitleControl};

use crate::screen::pages::records::extension_state;
use crate::settings_view::SettingsView;
use crate::settings_view::automation::{ShownGroup, ShownRow};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Shown {
    pub page: String,
    pub search: String,
    pub rows: Vec<ShownRow>,
    pub cards: Vec<ShownGroup>,
    pub dialog: Option<ShownGroup>,
}

impl Shown {
    fn of(
        state: &State,
        records: &dyn RecordBackend,
    ) -> Self {
        let page = state.page();
        let source = page.and_then(Page::cards);
        let cards = source.map_or_default(|source| records.cards(source));
        Self {
            page: page.map_or_default(|page| page.id().as_str().to_owned()),
            search: state.query().to_owned(),
            rows: page.map_or_default(|page| listed(state, records, page)),
            cards: cards.iter().map(ShownGroup::of_card).collect(),
            dialog: None,
        }
    }
}

fn listed(
    state: &State,
    records: &dyn RecordBackend,
    page: &Page,
) -> Vec<ShownRow> {
    let settings = page
        .rows()
        .filter(|row| state.row_visible(row))
        .map(|row| ShownRow::of_setting(state, row));
    let shortcuts = shown_blocks(state, page)
        .filter_map(|block| match block {
            Block::Shortcuts(group) => Some(group),
            _ => None,
        })
        .flat_map(|group| of_group(state, group));
    let listed = shown_blocks(state, page)
        .filter_map(|block| match block {
            Block::List(list) => Some(list.source()),
            Block::Banner(banner) => Some(banner.source()),
            _ => None,
        })
        .flat_map(|source| of_source(records, source));
    title_switch(records, page)
        .into_iter()
        .chain(settings)
        .chain(shortcuts)
        .chain(listed)
        .collect()
}

fn title_switch(
    records: &dyn RecordBackend,
    page: &Page,
) -> Option<ShownRow> {
    let TitleControl::ExtensionSwitch(extension) = page.title_control()? else {
        return None;
    };
    let record = extension_state::listed(records, extension)?;
    let flag = record.flags().first()?;
    Some(ShownRow::of_flag(record.id(), flag))
}

fn shown_blocks<'a>(
    state: &'a State,
    page: &'a Page,
) -> impl Iterator<Item = &'a Block> {
    page.blocks()
        .iter()
        .enumerate()
        .filter(|(index, _)| state.block_visible(*index))
        .map(|(_, block)| block)
}

fn of_source(
    records: &dyn RecordBackend,
    source: &str,
) -> Vec<ShownRow> {
    let Records::Ready(listed) = records.records(source) else {
        return Vec::new();
    };
    listed.iter().flat_map(ShownRow::of_record).collect()
}

fn of_group(
    state: &State,
    group: &ShortcutGroup,
) -> Vec<ShownRow> {
    group
        .shortcuts()
        .iter()
        .map(|shortcut| ShownRow::of_shortcut(state, (group, shortcut)))
        .collect()
}

impl SettingsView {
    pub fn shown(&self) -> Shown {
        let review = self.review_shown();
        let review = review.map(|shown| ShownGroup::of_review(&shown.review));
        Shown {
            dialog: review,
            ..Shown::of(&self.state, self.records.as_ref())
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use settings::{
        AGENT_RECORDS, Card, CardSource, EXTENSION_RECORDS, Fact, Line, Record, RecordFlag, Review,
        ReviewAsk, ReviewPurpose,
    };

    use super::*;
    use crate::interaction::Intent;
    use crate::screen::pages::records::test_support::{extension_backend, open_backed};
    use crate::test_support::{backend, inspect, open, open_with, run};

    #[gpui::test]
    fn the_shown_page_lists_its_visible_rows_with_their_values(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let shown = inspect(&harness, cx, SettingsView::shown);
        assert_eq!(shown.page, "appearance");
        assert_eq!(shown.search, "");
        assert!(!shown.rows.is_empty(), "the page has rows");
        let first = harness.view.read_with(cx, |view, _| {
            view.state
                .page()
                .and_then(|page| page.rows().next())
                .map(|row| row.key().as_str().to_owned())
        });
        assert_eq!(shown.rows.first().map(|row| row.key.clone()), first);
    }

    #[gpui::test]
    fn a_search_narrows_the_shown_page_and_is_reported(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        harness
            .view
            .update(cx, |view, _| view.state.set_query("font"));
        let shown = inspect(&harness, cx, SettingsView::shown);
        assert_eq!(shown.search, "font");
        let all = inspect(&harness, cx, |view| {
            view.state.page().map(|page| page.rows().count())
        });
        assert!(
            !shown.rows.is_empty() && Some(shown.rows.len()) < all,
            "{:?}",
            shown.rows
        );
    }

    #[gpui::test]
    fn a_shortcut_page_lists_each_command_with_its_chord(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "keybindings");
        let shown = inspect(&harness, cx, SettingsView::shown);
        let (label, chord) = value_of_key(&shown, "navigation.toggleConsole").unwrap();
        assert_eq!(label, "Toggle console");
        assert!(!chord.is_empty(), "a bound or Unbound text");
    }

    fn value_of_key(
        shown: &Shown,
        key: &str,
    ) -> Option<(String, String)> {
        shown
            .rows
            .iter()
            .find(|row| row.key == key)
            .map(|row| (row.label.clone(), row.value.clone()))
    }

    #[gpui::test]
    fn a_record_of_a_shown_list_is_a_row_and_each_of_its_switches_another(cx: &mut TestAppContext) {
        let agent = Record::new("mine", "Mine")
            .tag("Custom")
            .line(Line::plain("models, line 12: unknown field").aside("strict"))
            .flag(RecordFlag::new("mcp", "Tools").on())
            .flag(RecordFlag::new("enabled", "Enabled"));
        let backend = backend().with_records(AGENT_RECORDS, Records::Ready(vec![agent]));
        let (harness, cx) = open_with(cx, "providers", backend);
        let shown = inspect(&harness, cx, SettingsView::shown);
        let found = ["mine", "mine.mcp", "mine.enabled"].map(|key| value_of_key(&shown, key));
        let row = |label: &str, value: &str| Some((label.to_owned(), value.to_owned()));
        assert_eq!(
            found,
            [
                row("Mine", "Custom\nmodels, line 12: unknown field · strict"),
                row("Tools", "on"),
                row("Enabled", "off"),
            ]
        );
    }

    fn run_git() -> ReviewAsk {
        ReviewAsk {
            label: "Run git".to_owned(),
            sentence: "Git wants to run git.".to_owned(),
        }
    }

    fn turn_on() -> Review {
        Review {
            purpose: ReviewPurpose::TurnOn,
            name: "Git".to_owned(),
            description: String::new(),
            version: "1.0.0".to_owned(),
            author: "Crowbar".to_owned(),
            host: None,
            adds: Vec::new(),
            asks: vec![run_git()],
            tools: Vec::new(),
            commands: Vec::new(),
            reviewed: String::new(),
            refused_answer: None,
        }
    }

    #[gpui::test]
    fn an_extension_page_reports_its_switch_its_cards_and_its_open_dialog(cx: &mut TestAppContext) {
        let git = Record::new("git", "Git").flag(RecordFlag::new("enabled", "Enabled"));
        let state = Fact::new("State", Line::plain("Off"));
        let backend = extension_backend(vec![(EXTENSION_RECORDS, vec![git])])
            .with_cards(
                CardSource::Extension("git".to_owned()),
                vec![Card::new("Activity").fact(state)],
            )
            .with_review("git", turn_on());
        let (harness, cx) = open_backed(cx, "extension-git", (backend, None));
        let shown = inspect(&harness, cx, SettingsView::shown);
        assert_eq!(
            value_of_key(&shown, "git.enabled").map(|(_, on)| on),
            Some("off".to_owned())
        );
        assert_eq!(shown.cards[0].title, "Activity");
        assert_eq!(shown.cards[0].rows[0].value, "Off");
        assert_eq!(shown.dialog, None);
        let switched = Intent::Flag {
            source: EXTENSION_RECORDS.to_owned(),
            record: "git".to_owned(),
            flag: "enabled".to_owned(),
            on: true,
        };
        run(&harness, switched, cx);
        let dialog = inspect(&harness, cx, SettingsView::shown).dialog.unwrap();
        assert_eq!(dialog.title, "Turn on Git?");
        assert_eq!(dialog.rows[1].label, "Run git");
    }
}
