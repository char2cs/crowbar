use layout::{Layout, Tab, TabId};
use serde::Serialize;

type Drawn<'a> = dyn Fn(TabId) -> Option<String> + 'a;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct TabEntry {
    id: String,
    title: String,
    active: bool,
}

impl TabEntry {
    pub(crate) fn listed(
        layout: &Layout,
        (space, drawn): (&str, &Drawn<'_>),
    ) -> Vec<Self> {
        let showing = layout.showing(space).map(Tab::id);
        layout
            .tabs()
            .iter()
            .filter(|tab| tab.space() == space)
            .map(|tab| Self {
                id: tab.id().0.to_string(),
                title: drawn(tab.id()).unwrap_or_default(),
                active: showing == Some(tab.id()),
            })
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use layout::Command;

    use super::*;

    fn add_tab(
        layout: &mut Layout,
        (id, space): (u64, &str),
    ) {
        let add = Command::AddTab {
            id: TabId(id),
            title: format!("tab {id}"),
            space: layout::SpaceId::new(space),
        };
        layout.apply(add).unwrap();
    }

    fn layout_of(tabs: &[(u64, &str)]) -> Layout {
        let mut layout = Layout::default();
        for tab in tabs {
            add_tab(&mut layout, *tab);
        }
        layout
    }

    #[test]
    fn the_tabs_of_the_space_are_listed_with_the_last_added_one_shown() {
        let layout = layout_of(&[(1, "a"), (2, "b"), (3, "a")]);
        let drawn = |id: TabId| Some(format!("drawn {}", id.0));
        let listed: Vec<_> = TabEntry::listed(&layout, ("a", &drawn))
            .into_iter()
            .map(|tab| (tab.id, tab.title, tab.active))
            .collect();
        let first = ("1".to_owned(), "drawn 1".to_owned(), false);
        let third = ("3".to_owned(), "drawn 3".to_owned(), true);
        assert_eq!(listed, [first, third]);
        assert_eq!(TabEntry::listed(&layout, ("none", &drawn)), []);
    }
}
