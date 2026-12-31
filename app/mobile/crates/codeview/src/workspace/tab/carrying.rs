use gpui::Context;
use layout::Command;
use protocol::PaneId;

use crate::workspace::Workspace;

impl Workspace {
    pub(crate) fn carry_to(
        &mut self,
        pane: &PaneId,
        onto: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let place = |wanted: &PaneId| {
            let tabs = self.group()?.tabs();
            tabs.iter().position(|tab| tab == wanted)
        };
        let Some((from, index)) = place(pane).zip(place(onto)) else {
            return;
        };
        if from != index {
            self.move_to(pane, index, cx);
        }
    }

    pub(crate) fn move_to(
        &mut self,
        pane: &PaneId,
        index: usize,
        cx: &mut Context<'_, Self>,
    ) {
        let pane = pane.clone();
        self.apply(vec![Command::ReorderPane { pane, index }], cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::{DropOperation, Phase, Request};

    use crate::test_support::screen::Screen;

    fn operation(reply: Option<Request>) -> DropOperation {
        match reply {
            Some(Request::Drop { operation, .. }) => operation,
            other => panic!("an answer: {other:?}"),
        }
    }

    #[gpui::test]
    fn a_held_tab_goes_where_the_finger_goes(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for name in ["a.rs", "b.rs", "c.rs"] {
            screen.open_file(name);
        }
        let held = screen.held_at("tab a.rs").expect("a tab is held");
        assert!(held.movable && held.groups.is_empty());
        screen.carry(&held.id, "tab a.rs", Phase::Began);
        let over = screen.carry(&held.id, "tab c.rs", Phase::Moved);
        assert_eq!(operation(over), DropOperation::Move);
        assert_eq!(screen.tabs(), ["b.rs", "c.rs", "a.rs"]);
        screen.carry(&held.id, "tab b.rs", Phase::Moved);
        let back = screen.carry(&held.id, "tab b.rs", Phase::Cancelled);
        assert_eq!(operation(back), DropOperation::Cancel);
        assert_eq!(screen.tabs(), ["a.rs", "b.rs", "c.rs"], "as it was before");
    }
}
