use layout::Layout;
use protocol::PaneId;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, PartialOrd, Ord)]
pub(crate) enum Surface {
    IdeTabs,
    Standalone,
}

impl Surface {
    pub(crate) fn of(
        layout: &Layout,
        pane: &PaneId,
    ) -> Self {
        let group = layout.tab_of(pane).and_then(|tab| tab.group_of(pane));
        match group {
            Some(group) if group.tabs().contains(pane) => Self::IdeTabs,
            _ => Self::Standalone,
        }
    }
}

#[cfg(test)]
mod tests {
    use layout::{Command, SpaceId, TabId};

    use super::*;
    use crate::test_support::{composing, instance};

    #[test]
    fn a_pane_in_a_tab_strip_is_an_ide_tab_and_a_composer_is_not() {
        let mut layout = composing(instance("n", "core.chat"));
        let composer = PaneId::new("n").unwrap();
        assert_eq!(
            Surface::of(&layout, &composer),
            Surface::Standalone,
            "composer"
        );
        let add = Command::AddTab {
            id: TabId(1),
            title: "t".into(),
            space: SpaceId::default(),
        };
        layout.apply(add).unwrap();
        let chat = Command::OpenPane {
            tab: TabId(1),
            instance: instance("c", "core.chat"),
            placement: None,
        };
        layout.apply(chat).unwrap();
        let tabbed = instance("r", "ext.git.review");
        let open = Command::OpenPane {
            tab: TabId(1),
            instance: tabbed.clone(),
            placement: None,
        };
        layout.apply(open).unwrap();
        assert_eq!(
            Surface::of(&layout, &tabbed.pane_id),
            Surface::IdeTabs,
            "tab strip"
        );
    }
}
