use protocol::PaneId;

use crate::identity::space_id::SpaceId;
use crate::layout::Layout;
use crate::layout::tab::Tab;
use crate::layout::tab::pane_instance::PaneInstance;

impl Layout {
    #[must_use]
    pub fn composer(
        &self,
        space: &str,
    ) -> Option<&PaneInstance> {
        let mut latest_first = self.composers.iter().rev();
        latest_first
            .find(|(owner, _)| owner.as_str() == space)
            .map(|(_, instance)| instance)
    }

    pub fn composers(&self) -> impl Iterator<Item = (&SpaceId, &PaneInstance)> {
        self.composers.iter()
    }

    pub fn pane_ids(&self) -> impl Iterator<Item = PaneId> + '_ {
        let composing = self.composers().map(|(_, found)| found.pane_id.clone());
        self.tabs.iter().flat_map(Tab::pane_ids).chain(composing)
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneState, Params};
    use serde_json::json;

    use super::*;
    use crate::layout::command::Command;
    use crate::test_support::layout_fixtures::chat;
    use crate::test_support::tab_fixtures::id;

    fn compose(
        name: &str,
        draft: &str,
    ) -> Command {
        Command::Compose {
            space: SpaceId::new("p1"),
            instance: chat(name, draft),
        }
    }

    fn held(
        layout: &Layout,
        name: &str,
    ) -> Option<(PaneState, Params)> {
        let found = layout.pane(&id(name))?;
        Some((found.state.clone(), found.params.clone()))
    }

    #[test]
    fn composing_a_known_composer_makes_it_current_again() {
        let mut layout = Layout::default();
        let typed = PaneState::new(json!({ "text": "hi" })).unwrap();
        let typing = Command::SetPaneState {
            pane: id("n"),
            state: typed.clone(),
        };
        for step in [compose("n", "draft-1"), typing, compose("m", "draft-2")] {
            layout.apply(step).unwrap();
        }
        let current = |layout: &Layout| layout.composer("p1").map(|found| found.pane_id.clone());
        assert_eq!(current(&layout), Some(id("m")), "last composed");
        layout.apply(compose("n", "draft-3")).unwrap();
        assert_eq!(current(&layout), Some(id("n")), "current again");
        let kept = (typed, chat("n", "draft-3").params);
        assert_eq!(held(&layout, "n"), Some(kept), "old state, new params");
        let order: Vec<PaneId> = layout.pane_ids().collect();
        assert_eq!(order, [id("m"), id("n")], "current last");
        assert_eq!(layout.composers().count(), 2, "no copy");
    }
}
