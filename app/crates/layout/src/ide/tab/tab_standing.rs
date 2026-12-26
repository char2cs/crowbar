use protocol::PaneId;

use crate::error::Result;
use crate::ide::standing::pane_standing::PaneStanding;
use crate::layout::tab::Tab;
use crate::layout::tab::pane_instance::PaneInstance;

impl Tab {
    pub(crate) fn is_top_level(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.standing(pane)
            .is_some_and(|standing| standing != PaneStanding::Ide)
    }

    fn standing(
        &self,
        pane: &PaneId,
    ) -> Option<PaneStanding> {
        self.panes
            .get(pane)
            .map(|instance| PaneStanding::of(&instance.type_id))
    }

    pub(crate) fn out_of_standing(&self) -> Vec<PaneId> {
        self.pane_ids()
            .into_iter()
            .filter(|pane| !self.stands(pane))
            .collect()
    }

    fn stands(
        &self,
        pane: &PaneId,
    ) -> bool {
        let (Some(group), Some(standing)) = (self.group_of(pane), self.standing(pane)) else {
            return false;
        };
        if group.chat() == Some(pane) {
            return standing == PaneStanding::Chat;
        }
        if group.chat().is_some() {
            return standing == PaneStanding::Ide;
        }
        standing == PaneStanding::Settings && group.top() == Some(pane)
    }

    pub(crate) fn drop_out_of_standing(&mut self) -> Result<Vec<PaneInstance>> {
        let breaking = self.out_of_standing();
        breaking.iter().map(|pane| self.take_pane(pane)).collect()
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, PaneTypeId};

    use crate::layout::tab::pane_instance::PaneInstance;
    use crate::layout::tree::edge::Edge;
    use crate::layout::tree::placement::Placement;
    use crate::test_support::tab_fixtures::{editor, id, order, pane, tab_with};

    fn pane_of_type(
        name: &str,
        type_id: &str,
    ) -> PaneInstance {
        PaneInstance {
            type_id: PaneTypeId::new(type_id).unwrap(),
            ..pane(name)
        }
    }

    #[test]
    fn only_a_chat_and_what_its_ide_holds_stand_in_a_tab() {
        let mut tab = tab_with(&["a"]);
        tab.open(editor("t1"), None).unwrap();
        assert!(tab.out_of_standing().is_empty(), "a chat and its IDE tab");
        let beside = Placement {
            target: id("a"),
            edge: Edge::Right,
        };
        tab.open(editor("t2"), Some(beside)).unwrap();
        assert_eq!(tab.out_of_standing(), [id("t2")], "alone beside it");
        tab.drop_out_of_standing().unwrap();
        assert_eq!(order(&tab), ["a", "t1"], "dropped");
        tab.validate().unwrap();
    }

    fn left_out(
        type_id: &str,
        name: &str,
        ide: Option<PaneInstance>,
    ) -> Vec<PaneId> {
        let mut tab = tab_with(&["a"]);
        let beside = Placement {
            target: id("a"),
            edge: Edge::Right,
        };
        tab.open(pane_of_type(name, type_id), Some(beside)).unwrap();
        if let Some(ide) = ide {
            tab.open(ide, None).unwrap();
        }
        tab.out_of_standing()
    }

    #[test]
    fn a_folder_pane_stands_with_its_own_ide_tab_and_an_extension_view_alone_does_not() {
        let cases = [
            ("core.folder", "f", Some(editor("t1")), Vec::new()),
            ("ext.dw.board", "v", None, vec![id("v")]),
        ];
        for (type_id, name, ide, expected) in cases {
            assert_eq!(left_out(type_id, name, ide), expected, "{type_id}");
        }
    }
}
