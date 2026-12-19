use layout::{Layout, PaneGroup, Tab};
use protocol::PaneId;

use crate::panes::surface::kinds::core::core_panes::THREAD_ID;

pub(crate) fn focused_chat(
    layout: &Layout,
    space: &str,
) -> Option<String> {
    let tab = layout.showing(space)?;
    chat_of_pane(layout, tab.focused()?)
}

pub(crate) fn focused_chat_pane(
    layout: &Layout,
    space: &str,
) -> Option<PaneId> {
    chat_pane(layout, &focused_chat(layout, space)?)
}

pub(crate) fn chat_pane(
    layout: &Layout,
    chat: &str,
) -> Option<PaneId> {
    let panes = layout.tabs().iter().flat_map(Tab::pane_ids);
    let mut instances = panes.filter_map(|pane| layout.pane(&pane));
    let host = instances
        .find(|found| found.type_id.is_chat() && found.params.get(THREAD_ID) == Some(chat));
    host.map(|found| found.pane_id.clone())
}

pub(crate) fn chat_of_pane(
    layout: &Layout,
    pane: &PaneId,
) -> Option<String> {
    let tab = layout.tab_of(pane)?;
    let chat = tab.group_of(pane).and_then(PaneGroup::chat);
    let instance = layout.pane(chat.unwrap_or(pane))?;
    instance.params.get(THREAD_ID).map(str::to_owned)
}

#[cfg(test)]
mod tests {
    use layout::{Command, PaneInstance, TabId};
    use protocol::{PaneId, PaneState, Params};

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::chat_type;

    fn open(
        layout: &mut Layout,
        params: Params,
    ) {
        let instance = PaneInstance {
            pane_id: PaneId::new("p1").unwrap(),
            type_id: chat_type().unwrap(),
            params,
            state: PaneState::default(),
        };
        let tab = TabId(1);
        let title = String::new();
        layout
            .apply(Command::AddTab {
                id: tab,
                title,
                space: layout::SpaceId::default(),
            })
            .unwrap();
        let placement = None;
        layout
            .apply(Command::OpenPane {
                tab,
                instance,
                placement,
            })
            .unwrap();
    }

    #[test]
    fn the_focused_pane_names_its_groups_chat() {
        let mut rig = crate::system::test_support::shell_rig();
        assert_eq!(focused_chat(rig.shell.layout(), ""), None, "nothing open");
        crate::system::test_support::open_chat(&mut rig.shell, "c7");
        assert_eq!(focused_chat(rig.shell.layout(), "").as_deref(), Some("c7"));
        let browser =
            crate::panes::surface::kinds::host::pane_spec::PaneSpec::browser("b1", "c7").unwrap();
        rig.shell.open_spec(browser);
        let layout = rig.shell.layout();
        let focused = layout.showing("").and_then(Tab::focused);
        let browser_focused = focused
            .and_then(|pane| layout.pane(pane))
            .is_some_and(|pane| pane.params.get("browserId") == Some("b1"));
        assert!(browser_focused, "the browser takes the focus");
        assert_eq!(
            focused_chat(layout, "").as_deref(),
            Some("c7"),
            "a browser beside it"
        );
    }

    #[test]
    fn a_chat_is_hosted_only_while_its_own_pane_is_open() {
        let mut rig = crate::system::test_support::shell_rig();
        crate::system::test_support::open_chat(&mut rig.shell, "c7");
        let layout = rig.shell.layout();
        let cases = [("c7", focused_chat_pane(layout, "")), ("c8", None)];
        for (chat, expected) in cases {
            assert_eq!(chat_pane(layout, chat), expected, "{chat}");
        }
        assert!(focused_chat_pane(layout, "").is_some(), "c7 is open");
        assert_eq!(focused_chat_pane(&Layout::default(), ""), None);
    }

    #[test]
    fn a_pane_without_a_chat_names_none() {
        let mut layout = Layout::default();
        open(&mut layout, Params::default());
        assert_eq!(focused_chat(&layout, ""), None);
    }
}
