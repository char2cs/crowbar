use protocol::{PaneId, WindowHeader};
use webview::{Bounds, Corners, Placement};

use crate::error::Result;
use crate::pane_host::panel::modal_page::ModalPage;
use crate::pane_host::panel::sidebar_panel::SidebarPanel;
use crate::pane_host::reconcile::Ground;

#[derive(Debug, Clone, PartialEq)]
pub struct VisiblePane {
    pub pane: PaneId,
    pub bounds: Bounds,
    pub page: Bounds,
    pub keyboard: Option<f64>,
    pub opacity: f32,
    pub corners: Corners,
    pub panel: Option<SidebarPanel>,
    pub modal: Option<ModalPage>,
    pub header: WindowHeader,
    pub ground: Ground,
}

impl VisiblePane {
    #[must_use]
    pub fn whole(
        pane: PaneId,
        bounds: Bounds,
        corners: Corners,
    ) -> Self {
        Self {
            pane,
            bounds,
            page: bounds,
            keyboard: None,
            opacity: 1.0,
            corners,
            panel: None,
            modal: None,
            header: WindowHeader::default(),
            ground: Ground::Window,
        }
    }

    pub fn sidebar(
        panel: SidebarPanel,
        bounds: Bounds,
        corners: Corners,
    ) -> Result<Self> {
        let pane = panel.pane_id()?;
        Ok(Self {
            panel: Some(panel),
            ..Self::whole(pane, bounds, corners)
        })
    }

    pub fn modal(
        page: ModalPage,
        bounds: Bounds,
        corners: Corners,
    ) -> Result<Self> {
        let pane = page.pane_id()?;
        Ok(Self {
            modal: Some(page),
            ..Self::whole(pane, bounds, corners)
        })
    }

    pub(crate) fn placement(&self) -> Placement {
        Placement {
            page: self.page.on_whole_points(),
            clip: self.bounds.on_whole_points(),
            opacity: self.opacity,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_pane_s_page_is_placed_inside_what_is_visible_of_it() {
        let bounds = Bounds {
            x: 1.0,
            y: 2.0,
            width: 3.0,
            height: 4.0,
        };
        let pane = PaneId::new("p1").unwrap();
        let whole = VisiblePane::whole(pane, bounds, Corners::default());
        assert_eq!(whole.placement(), Placement::whole(bounds));
        let page = Bounds { x: -5.0, ..bounds };
        let slid = VisiblePane {
            page,
            opacity: 0.0,
            ..whole
        };
        let placed = Placement {
            page,
            clip: bounds,
            opacity: 0.0,
        };
        assert_eq!(slid.placement(), placed);
    }

    fn in_window(rect: layout::Rect) -> Bounds {
        Bounds {
            x: 294.0 + f64::from(rect.x),
            y: 42.0 + f64::from(rect.y),
            width: f64::from(rect.width),
            height: f64::from(rect.height),
        }
    }

    fn on_whole_points(bounds: Bounds) -> bool {
        let Bounds {
            x,
            y,
            width,
            height,
        } = bounds;
        [x, y, x + width, y + height]
            .iter()
            .all(|side| side.fract() == 0.0)
    }

    fn docked_chat(edge: layout::Edge) -> Placement {
        use layout::{IdeFrame, IdeStop, Rect};
        let area = Rect {
            x: 0.0,
            y: 0.0,
            width: 1001.0,
            height: 701.0,
        };
        let docked = IdeFrame::of(IdeStop::Dock(edge), edge, area, 0.45);
        let pane = PaneId::new("chat").unwrap();
        let shown = VisiblePane {
            page: in_window(docked.chat_shown),
            ..VisiblePane::whole(pane, in_window(docked.chat), Corners::default())
        };
        shown.placement()
    }

    #[test]
    fn a_chat_docked_beside_its_card_is_placed_on_whole_points() {
        for edge in [layout::Edge::Left, layout::Edge::Right] {
            let placed = docked_chat(edge);
            let whole = on_whole_points(placed.page) && on_whole_points(placed.clip);
            assert!(whole, "{edge:?}: {placed:?}");
        }
    }
}
