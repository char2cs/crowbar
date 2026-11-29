use layout::Layout;

use crate::panes::ide::closed_tab::ClosedTab;
use crate::panes::ide::known_chats::KnownChats;
use crate::panes::kinds::core_panes::THREAD_ID;
use crate::panes::kinds::pane_spec::PaneSpec;
use crate::panes::tracking::focused_chat::chat_pane;

#[derive(Debug, Clone)]
pub(crate) enum ClosedItem {
    File(PaneSpec),
    View(ClosedTab),
}

impl ClosedItem {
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
    use crate::test_support::{open_chat, shell_rig};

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
