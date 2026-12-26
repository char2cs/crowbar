use layout::{Layout, Tab};
use serde::Serialize;
use sidebar::Mode;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct FocusEntry {
    pane: Option<String>,
    tab: Option<String>,
    section: String,
}

impl FocusEntry {
    pub(crate) fn of(
        layout: &Layout,
        (space, section): (&str, Mode),
    ) -> Self {
        let showing = layout.showing(space);
        Self {
            pane: showing.and_then(Tab::focused).map(ToString::to_string),
            tab: showing.map(|tab| tab.id().0.to_string()),
            section: section_name(&section),
        }
    }
}

fn section_name(section: &Mode) -> String {
    match section {
        Mode::Chats => "chats".to_owned(),
        Mode::Files => "files".to_owned(),
        Mode::Extension(panel) => format!("ext.{}.{}", panel.extension, panel.panel),
    }
}

#[cfg(test)]
mod tests {
    use layout::{Command, SpaceId, TabId};

    use super::*;

    #[test]
    fn sections_are_named_in_lowercase() {
        let cases = [
            (Mode::Chats, "chats"),
            (Mode::Files, "files"),
            (
                Mode::Extension(sidebar::ExtensionPanel::new("git", "changes")),
                "ext.git.changes",
            ),
        ];
        for (section, name) in cases {
            assert_eq!(section_name(&section), name);
        }
    }

    #[test]
    fn the_focus_names_the_shown_tab_and_the_section_and_nothing_else_for_an_empty_space() {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(4),
            title: "Chat".into(),
            space: SpaceId::new("a"),
        };
        layout.apply(add).unwrap();
        let shown = FocusEntry::of(&layout, ("a", Mode::Files));
        assert_eq!(
            (
                shown.tab.as_deref(),
                shown.pane.as_deref(),
                shown.section.as_str()
            ),
            (Some("4"), None, "files")
        );
        let empty = FocusEntry::of(&layout, ("none", Mode::Chats));
        assert_eq!(
            (empty.tab, empty.pane, empty.section),
            (None, None, "chats".to_owned())
        );
    }
}
