use layout::{IdeFrame, IdeStop, PaneGroup, Rect, SidebarSide};

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct IdeGeometry {
    pub(crate) area: Rect,
    pub(crate) share: f32,
    pub(crate) edge: layout::Edge,
    pub(crate) stop: IdeStop,
}

impl IdeGeometry {
    pub(crate) fn of(
        group: &PaneGroup,
        area: Rect,
        side: SidebarSide,
    ) -> Option<Self> {
        Some(Self {
            area,
            share: group.chat_share(),
            edge: group.ide_edge_in(area, side),
            stop: group.ide_stop_in(area, side)?,
        })
    }

    pub(crate) fn frame(
        &self,
        stop: IdeStop,
    ) -> IdeFrame {
        let context = stop.edge().unwrap_or(self.edge);
        IdeFrame::of(stop, context, self.area, self.share)
    }
}

#[cfg(test)]
mod tests {
    use layout::{Command, Edge, EditorView};

    use super::*;
    use crate::test_support::{layout_of, open_tab, pane_id};

    #[test]
    fn a_stop_s_frame_comes_from_its_own_edge_and_a_full_one_from_the_pane_s() {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let (pane, view) = (pane_id("a"), EditorView::Open);
        layout
            .apply(Command::PlaceIde {
                pane,
                view,
                edge: Edge::Left,
            })
            .expect("placed");
        let group = layout
            .showing("")
            .and_then(|tab| tab.group_of(&pane_id("a")));
        let area = Rect {
            x: 0.0,
            y: 0.0,
            width: 1000.0,
            height: 700.0,
        };
        let geometry = IdeGeometry::of(group.expect("a group"), area, SidebarSide::Left);
        let geometry = geometry.expect("a chat");
        assert_eq!(geometry.stop, IdeStop::Dock(Edge::Left));
        let cases = [
            (IdeStop::Closed(Edge::Top), Edge::Top),
            (IdeStop::Full, Edge::Left),
        ];
        for (stop, context) in cases {
            let expected = IdeFrame::of(stop, context, area, geometry.share);
            assert_eq!(geometry.frame(stop), expected, "{stop:?}");
        }
    }
}
