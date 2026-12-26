use layout::{Layout, PaneInstance, Tab};
use serde::{Deserialize, Serialize};

use crate::panes::strip::ide::closed::closed_tab::ClosedTab;
use crate::panes::strip::ide::closed::known_chats::KnownChats;
use crate::panes::strip::tracking::focus::tab_context::{context_of, host_pane};
use crate::panes::surface::kinds::host::pane_opener::held_tab;
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub(crate) enum ClosedItem {
    #[serde(rename = "file")]
    Pane(PaneSpec),
    View(ClosedTab),
}

impl ClosedItem {
    pub(super) fn tab(&self) -> Option<&Tab> {
        let Self::View(closed) = self else {
            return None;
        };
        Some(&closed.tab)
    }

    pub(super) fn shows_pane_in(
        &self,
        held: &[&PaneInstance],
    ) -> bool {
        let Self::Pane(spec) = self else {
            return false;
        };
        held.iter()
            .any(|pane| pane.type_id == spec.type_id && pane.params == spec.params)
    }

    pub(super) fn is_chatless_in(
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
            Self::Pane(_) => self.hosted_pane(layout).map(Self::Pane),
            Self::View(closed) => closed.restorable(layout, known).map(Self::View),
        }
    }

    pub(crate) fn hosted_pane(
        &self,
        layout: &Layout,
    ) -> Option<PaneSpec> {
        let Self::Pane(spec) = self else {
            return None;
        };
        host_pane(layout, &spec.params)?;
        (!is_open(layout, spec)).then(|| spec.clone())
    }
}

fn is_open(
    layout: &Layout,
    spec: &PaneSpec,
) -> bool {
    let context = spec.type_id.extension().and(context_of(&spec.params));
    match context {
        Some(context) => held_tab(layout, &spec.type_id, context).is_some(),
        None => layout.find_pane(&spec.type_id, &spec.params).is_some(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::system::test_support::{open_chat, shell_rig};

    #[test]
    fn a_pane_can_return_only_while_its_chat_is_open() {
        let mut rig = shell_rig();
        let file = ClosedItem::Pane(PaneSpec::editor("t1", "src/a.ts").unwrap());
        let returns = |layout: &Layout| file.restorable(layout, (rig.space.as_ref(), "")).is_some();
        assert!(!returns(rig.shell.layout()), "nowhere to put it");
        open_chat(&mut rig.shell, "t1");
        assert!(returns(rig.shell.layout()));
    }
}
