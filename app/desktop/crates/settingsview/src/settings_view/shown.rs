use settings::{Page, State};

use crate::settings_view::SettingsView;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Shown {
    pub page: String,
    pub search: String,
    pub rows: Vec<(String, String)>,
}

impl Shown {
    fn of(state: &State) -> Self {
        let page = state.page();
        Self {
            page: page.map_or_default(|page| page.id().as_str().to_owned()),
            search: state.query().to_owned(),
            rows: page
                .into_iter()
                .flat_map(Page::rows)
                .filter(|row| state.row_visible(row))
                .map(|row| (row.key().as_str().to_owned(), state.field_text(row)))
                .collect(),
        }
    }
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
        assert_eq!(shown.rows.first().map(|row| row.0.clone()), first);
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
}
