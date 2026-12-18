use layout::{Layout, PaneInstance, Tab};
use serde::{Deserialize, Serialize};

use crate::panes::strip::ide::closed::closed_tab::ClosedTab;
use crate::panes::strip::ide::closed::known_chats::KnownChats;
use crate::panes::strip::tracking::focus::focused_chat::chat_pane;
use crate::panes::surface::kinds::core::core_panes::THREAD_ID;
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub(crate) enum ClosedItem {
    File(PaneSpec),
    View(ClosedTab),
}

impl ClosedItem {
    pub(crate) fn tab(&self) -> Option<&Tab> {
        let Self::View(closed) = self else {
            return None;
        };
        Some(&closed.tab)
    }

    pub(crate) fn shows_file_in(
        &self,
        held: &[&PaneInstance],
    ) -> bool {
        let Self::File(spec) = self else {
            return false;
        };
        held.iter()
            .any(|pane| pane.type_id == spec.type_id && pane.params == spec.params)
    }

    pub(crate) fn is_chatless_in(
        &self,
        spaces: &[String],
    ) -> bool {
        let Self::View(closed) = self else {
            return false;
        };
        !closed.has_chat() && spaces.iter().any(|gone| gone == closed.tab.space())
    }

    pub(crate) fn restorable(
        &self,
        layout: &Layout,
        known: (&dyn KnownChats, &str),
    ) -> Option<Self> {
        match self {
            Self::File(_) => self.hosted_file(layout).map(Self::File),
            Self::View(closed) => closed.restorable(layout, known).map(Self::View),
        }
    }

    pub(crate) fn hosted_file(
        &self,
        layout: &Layout,
    ) -> Option<PaneSpec> {
        let Self::File(spec) = self else {
            return None;
        };
        let chat = spec.params.get(THREAD_ID);
        chat.and_then(|chat| chat_pane(layout, chat))?;
        Some(spec.clone())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::system::test_support::{open_chat, shell_rig};

    #[test]
    fn a_file_can_return_only_while_its_chat_is_open() {
        let mut rig = shell_rig();
        let file = ClosedItem::File(PaneSpec::editor("t1", "src/a.ts").unwrap());
        let returns = |layout: &Layout| file.restorable(layout, (rig.space.as_ref(), "")).is_some();
        assert!(!returns(rig.shell.layout()), "nowhere to put it");
        open_chat(&mut rig.shell, "t1");
        assert!(returns(rig.shell.layout()));
    }
}
