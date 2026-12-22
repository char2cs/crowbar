use layout::{Command, Edge, Presentation, Rect, ViewMode};
use protocol::PaneId;

const WITH_POINTER: f32 = 1.0;
const AGAINST_POINTER: f32 = -1.0;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct ChatSashGrab {
    chat: PaneId,
    mode: ViewMode,
    area: Rect,
    extent: f32,
    pointer: f32,
    sign: f32,
}

impl ChatSashGrab {
    pub(crate) fn begin(
        chat: PaneId,
        laid: (&Presentation, Rect),
        edge: Edge,
        pointer: (f32, f32),
    ) -> Option<Self> {
        let (shown, area) = laid;
        shown.chat?;
        let extent = room_before(shown.sash?, area, edge);
        let sign = match edge {
            Edge::Left | Edge::Top => AGAINST_POINTER,
            Edge::Right | Edge::Bottom => WITH_POINTER,
        };
        Some(Self {
            chat,
            mode: shown.mode,
            area,
            extent,
            pointer: along(shown.mode, pointer),
            sign,
        })
    }

    pub(crate) fn resize(
        &self,
        pointer: (f32, f32),
    ) -> Command {
        let moved = along(self.mode, pointer) - self.pointer;
        let wanted = self.extent + self.sign * moved;
        Command::ResizeChat {
            pane: self.chat.clone(),
            share: Presentation::chat_share_for(self.mode, self.area, wanted),
        }
    }
}

fn room_before(
    sash: Rect,
    area: Rect,
    edge: Edge,
) -> f32 {
    match edge {
        Edge::Right => sash.x - area.x,
        Edge::Left => area.x + area.width - sash.x - sash.width,
        Edge::Bottom => sash.y - area.y,
        Edge::Top => area.y + area.height - sash.y - sash.height,
    }
}

fn along(
    mode: ViewMode,
    (x, y): (f32, f32),
) -> f32 {
    match mode {
        ViewMode::Stacked => y,
        _ => x,
    }
}

#[cfg(test)]
mod tests {
    use layout::SidebarSide;

    use super::*;
    use crate::test_support::{layout_of, open_tab, pane_id};

    #[test]
    fn a_chat_grows_as_the_pointer_moves_toward_the_ide_whichever_edge_holds_it() {
        let area = Rect {
            x: 0.0,
            y: 0.0,
            width: 1006.0,
            height: 806.0,
        };
        let cases = [
            (Edge::Right, (100.0, 0.0), 0.55),
            (Edge::Left, (-100.0, 0.0), 0.55),
            (Edge::Bottom, (0.0, 80.0), 0.55),
            (Edge::Top, (0.0, -80.0), 0.55),
        ];
        for (edge, moved, expected) in cases {
            let share = dragged(edge, area, moved);
            assert!((share - expected).abs() < 1e-3, "{edge:?}: {share}");
        }
    }

    fn dragged(
        edge: Edge,
        area: Rect,
        (x, y): (f32, f32),
    ) -> f32 {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let placed = Command::PlaceIde {
            pane: pane_id("a"),
            edge,
            view: layout::EditorView::Open,
        };
        layout.apply(placed).expect("placed");
        let group = layout
            .showing("")
            .and_then(|tab| tab.group_of(&pane_id("a")))
            .expect("group");
        let shown = Presentation::of(group, area, SidebarSide::Left);
        let grab = ChatSashGrab::begin(pane_id("a"), (&shown, area), edge, (500.0, 500.0));
        match grab.expect("grab").resize((500.0 + x, 500.0 + y)) {
            Command::ResizeChat { share, .. } => share,
            other => panic!("expected a chat resize, got {other:?}"),
        }
    }
}
