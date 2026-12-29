use layout::{Layout, Tab};
use protocol::PaneId;
use serde::Serialize;

use crate::panes::strip::ide::tab::tab_looks::tab_look;
use crate::panes::strip::tracking::dirty::titles::Titles;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct PaneEntry {
    id: String,
    tab: String,
    kind: String,
    title: String,
    focused: bool,
    selected: bool,
}

impl PaneEntry {
    pub(crate) fn listed(
        layout: &Layout,
        (space, titles): (&str, &Titles),
    ) -> Vec<Self> {
        let Some(tab) = layout.showing(space) else {
            return Vec::new();
        };
        let panes = tab.pane_ids();
        let entry = |pane: &PaneId| Self::of(pane, (layout, tab), titles);
        panes.iter().filter_map(entry).collect()
    }

    fn of(
        pane: &PaneId,
        (layout, tab): (&Layout, &Tab),
        titles: &Titles,
    ) -> Option<Self> {
        let instance = layout.pane(pane)?;
        let reported = titles.get(pane).map(|title| title.to_string());
        Some(Self {
            id: pane.to_string(),
            tab: tab.id().0.to_string(),
            kind: instance.type_id.as_str().to_owned(),
            title: tab_look(instance, reported.as_deref()).label.to_string(),
            focused: tab.focused() == Some(pane),
            selected: selected_in(tab, pane),
        })
    }
}

fn selected_in(
    tab: &Tab,
    pane: &PaneId,
) -> bool {
    let strip = tab.group_of(pane);
    strip.is_some_and(|strip| strip.active_tab() == Some(pane))
}

#[cfg(test)]
mod tests {
    use protocol::PaneTitle;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::TERMINAL;
    use crate::system::test_support::terminal_layout;

    #[test]
    fn the_panes_of_the_shown_tab_carry_id_kind_title_and_focus() {
        let layout = terminal_layout(None);
        let titles = Titles::default();
        let listed = PaneEntry::listed(&layout, ("", &titles));
        let terminal = listed.iter().find(|pane| pane.id == "t1").unwrap();
        assert_eq!(
            (terminal.kind.as_str(), terminal.title.as_str()),
            (TERMINAL, "Terminal")
        );
        assert_eq!(listed.len(), 2, "the host chat and the terminal");
        let selected: Vec<bool> = listed.iter().map(|pane| pane.selected).collect();
        assert_eq!(selected, [false, true], "only a tab of the strip");
        titles.set(
            PaneId::new("t1").unwrap(),
            PaneTitle::new("cargo test").unwrap(),
        );
        let retitled = PaneEntry::listed(&layout, ("", &titles));
        let terminal = retitled.iter().find(|pane| pane.id == "t1").unwrap();
        assert_eq!(terminal.title, "cargo test");
        assert_eq!(PaneEntry::listed(&layout, ("none", &titles)), []);
    }
}
