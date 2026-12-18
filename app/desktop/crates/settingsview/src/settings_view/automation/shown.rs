use settings::{Block, Page, ShortcutGroup, State};

use crate::settings_view::SettingsView;
use crate::settings_view::automation::ShownRow;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Shown {
    pub page: String,
    pub search: String,
    pub rows: Vec<ShownRow>,
}

impl Shown {
    fn of(state: &State) -> Self {
        let page = state.page();
        Self {
            page: page.map_or_default(|page| page.id().as_str().to_owned()),
            search: state.query().to_owned(),
            rows: page.map_or_default(|page| listed(state, page)),
        }
    }
}

fn listed(
    state: &State,
    page: &Page,
) -> Vec<ShownRow> {
    let settings = page
        .rows()
        .filter(|row| state.row_visible(row))
        .map(|row| ShownRow::of_setting(state, row));
    let shortcuts = shown_groups(state, page).flat_map(|group| of_group(state, group));
    settings.chain(shortcuts).collect()
}

fn shown_groups<'a>(
    state: &'a State,
    page: &'a Page,
) -> impl Iterator<Item = &'a ShortcutGroup> {
    page.blocks()
        .iter()
        .enumerate()
        .filter(|(index, _)| state.block_visible(*index))
        .filter_map(|(_, block)| match block {
            Block::Shortcuts(group) => Some(group),
            _ => None,
        })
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
        Shown::of(&self.state)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::{inspect, open};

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
}
