use protocol::PaneId;
use webview::{Bounds, Corners, Placement};

#[derive(Debug, Clone, PartialEq)]
pub struct VisiblePane {
    pub pane: PaneId,
    pub bounds: Bounds,
    pub page: Bounds,
    pub opacity: f32,
    pub corners: Corners,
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
            opacity: 1.0,
            corners,
        }
    }

    pub(crate) fn placement(&self) -> Placement {
        Placement {
            page: self.page,
            clip: self.bounds,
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
}
