use layout::{Rect, Tab};
use layoutview::{ChromeContext, PaneFrame, PaneSource, pane_holes_with};
use panehost::{Covered, Overlays, VisiblePane};
use protocol::PaneId;
use ui::Appearance;
use webview::Bounds;

use crate::panes::content::single_precision::single_precision;
use crate::shell::window::pixels;

pub(crate) fn visible_panes(
    tab: Option<&Tab>,
    area: Bounds,
    framing: (ChromeContext, Appearance),
    source: &dyn PaneSource,
) -> Vec<VisiblePane> {
    let Some(tab) = tab else {
        return Vec::new();
    };
    pane_holes_with(tab, local_of(area), framing, source)
        .into_iter()
        .map(|hole| VisiblePane {
            bounds: placed(area, hole.rect),
            corners: rounded(hole.radius),
            pane: hole.pane,
        })
        .collect()
}

pub(crate) fn visible_composer(
    pane: PaneId,
    area: Bounds,
    chrome: ChromeContext,
) -> VisiblePane {
    let local = local_of(area);
    let frame = PaneFrame::new(local, local, chrome);
    VisiblePane {
        pane,
        bounds: placed(area, frame.hole),
        corners: rounded(frame.radius),
    }
}

fn local_of(area: Bounds) -> Rect {
    Rect {
        x: 0.0,
        y: 0.0,
        width: single_precision(area.width),
        height: single_precision(area.height),
    }
}

fn rounded(radius: layoutview::Corners) -> webview::Corners {
    webview::Corners {
        top_left: f64::from(radius.top_left),
        top_right: f64::from(radius.top_right),
        bottom_right: f64::from(radius.bottom_right),
        bottom_left: f64::from(radius.bottom_left),
    }
}

pub(crate) fn overlays(
    cover: &ui::Cover,
    handle: Option<Rect>,
    area: Bounds,
) -> Overlays {
    Overlays {
        covered: covered(cover),
        cutout: handle.map(|rect| placed(area, rect)),
        spared: None,
    }
}

fn covered(cover: &ui::Cover) -> Covered {
    if cover.whole() {
        return Covered::Everything;
    }
    let cards = cover.cards();
    if cards.is_empty() {
        return Covered::Nothing;
    }
    Covered::Areas(cards.into_iter().map(pixels::to_bounds).collect())
}

fn placed(
    area: Bounds,
    rect: Rect,
) -> Bounds {
    Bounds {
        x: area.x + f64::from(rect.x),
        y: area.y + f64::from(rect.y),
        width: f64::from(rect.width),
        height: f64::from(rect.height),
    }
}

#[cfg(test)]
mod tests {
    use ideshell::TabLooks;
    use layout::{Command, Layout, PaneInstance, TabId};
    use layoutview::{PaneChrome, PaneContent, PaneDetach, SidebarEdge};
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;

    struct NoChrome;

    impl PaneContent for NoChrome {
        fn content(
            &self,
            _pane: &PaneId,
            _window: &mut gpui::Window,
            _cx: &mut gpui::App,
        ) -> gpui::AnyElement {
            gpui::IntoElement::into_any_element(gpui::Empty)
        }
    }

    impl PaneChrome for NoChrome {}

    impl layoutview::BranchReview for NoChrome {}

    impl TabLooks for NoChrome {}

    impl PaneDetach for NoChrome {
        fn label(
            &self,
            _pane: &PaneId,
        ) -> gpui::SharedString {
            "pane".into()
        }

        fn preview(
            &self,
            _pane: &PaneId,
            _cx: &gpui::App,
        ) -> Option<gpui::AnyElement> {
            None
        }

        fn fresh_tab(
            &self,
            _pane: &PaneId,
        ) -> (TabId, String) {
            (TabId(99), String::new())
        }
    }

    fn chat_instance(id: &str) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new(id).unwrap(),
            type_id: PaneTypeId::new("core.chat").unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        }
    }

    fn one_pane_layout() -> Layout {
        let mut layout = Layout::default();
        layout
            .apply(Command::AddTab {
                id: TabId(1),
                title: "t".into(),
                space: layout::SpaceId::default(),
            })
            .unwrap();
        layout
            .apply(Command::OpenPane {
                tab: TabId(1),
                instance: chat_instance("p1"),
                placement: None,
            })
            .unwrap();
        layout
    }

    #[test]
    fn holes_sit_inside_the_area_in_window_coordinates() {
        let layout = one_pane_layout();
        let area = Bounds {
            x: 294.0,
            y: 42.0,
            width: 800.0,
            height: 600.0,
        };
        let chrome = ChromeContext {
            sidebar: SidebarEdge::Left,
            side: layout::SidebarSide::Left,
        };
        let panes = visible_panes(
            layout.showing(""),
            area,
            (chrome, Appearance::Dark),
            &NoChrome,
        );
        assert_eq!(panes.len(), 1, "one pane");
        let bounds = panes[0].bounds;
        assert!(
            bounds.x >= area.x && bounds.y >= area.y,
            "starts inside the area: {bounds:?}"
        );
        assert!(
            bounds.x + bounds.width <= area.x + area.width
                && bounds.y + bounds.height <= area.y + area.height,
            "ends inside the area: {bounds:?}"
        );
    }

    #[test]
    fn no_tab_means_no_panes_and_a_composer_fills_the_empty_pane_inside_its_frame() {
        let area = Bounds {
            x: 300.0,
            y: 40.0,
            width: 800.0,
            height: 600.0,
        };
        assert!(
            visible_panes(None, area, Default::default(), &NoChrome).is_empty(),
            "none"
        );
        let chrome = ChromeContext {
            sidebar: SidebarEdge::Left,
            side: layout::SidebarSide::Left,
        };
        let shown = visible_composer(PaneId::new("n").unwrap(), area, chrome);
        let alone = one_pane_layout();
        let tabbed = visible_panes(
            alone.showing(""),
            area,
            (chrome, Appearance::Dark),
            &NoChrome,
        );
        assert_eq!(shown.pane, PaneId::new("n").unwrap());
        assert_eq!(
            (shown.bounds, shown.corners),
            (tabbed[0].bounds, tabbed[0].corners),
            "where a lone pane would sit"
        );
    }
}
