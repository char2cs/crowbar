use layout::Rect;
use layoutview::{ChromeContext, PaneFrame, PaneHole};
use panehost::{Covered, Overlays, VisiblePane};
use protocol::{PaneId, WindowHeader};
use webview::Bounds;

use crate::panes::content::single_precision::single_precision;
use crate::shell::window::pixels;

pub(crate) fn visible_panes(
    holes: Vec<PaneHole>,
    area: Bounds,
    room: impl Fn(Rect) -> WindowHeader,
) -> Vec<VisiblePane> {
    holes
        .into_iter()
        .map(|hole| VisiblePane {
            header: room(hole.rect),
            page: placed(area, hole.rect),
            bounds: placed(area, hole.clip),
            corners: rounded(hole.radius),
            opacity: hole.opacity,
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
    VisiblePane::whole(pane, placed(area, frame.hole), rounded(frame.radius))
}

pub(crate) fn local_of(area: Bounds) -> Rect {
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
        typing: cover.typing(),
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
    use layoutview::{Corners, SidebarEdge};

    use super::*;

    const AREA: Bounds = Bounds {
        x: 294.0,
        y: 42.0,
        width: 800.0,
        height: 600.0,
    };

    const CHROME: ChromeContext = ChromeContext {
        sidebar: SidebarEdge::Left,
        side: layout::SidebarSide::Left,
        corner: None,
    };

    fn rect(
        x: f32,
        width: f32,
    ) -> Rect {
        Rect {
            x,
            y: 10.0,
            width,
            height: 100.0,
        }
    }

    fn hole(
        (rect, clip): (Rect, Rect),
        opacity: f32,
    ) -> PaneHole {
        PaneHole {
            pane: PaneId::new("p1").unwrap(),
            rect,
            clip,
            radius: Corners::default(),
            opacity,
        }
    }

    fn read(pane: &VisiblePane) -> (f64, f64, f64, f32) {
        let across = (pane.page.x, pane.page.width, pane.bounds.width);
        (across.0, across.1, across.2, pane.opacity)
    }

    #[test]
    fn a_hole_places_its_page_and_its_clip_inside_the_area_in_window_coordinates() {
        let cases = [
            (rect(0.0, 400.0), rect(0.0, 400.0), 1.0),
            (rect(500.0, 400.0), rect(500.0, 300.0), 0.0),
        ];
        for (page, clip, opacity) in cases {
            let holes = vec![hole((page, clip), opacity)];
            let unheaded = |_| WindowHeader::default();
            let seen: Vec<_> = visible_panes(holes, AREA, unheaded)
                .iter()
                .map(read)
                .collect();
            let x = AREA.x + f64::from(page.x);
            let expected = (x, f64::from(page.width), f64::from(clip.width), opacity);
            assert_eq!(seen, [expected], "{page:?}");
        }
    }

    #[test]
    fn a_composer_fills_the_empty_pane_inside_its_frame() {
        let shown = visible_composer(PaneId::new("n").unwrap(), AREA, CHROME);
        let local = local_of(AREA);
        let frame = PaneFrame::new(local, local, CHROME);
        assert_eq!(shown.pane, PaneId::new("n").unwrap());
        assert_eq!(
            (shown.bounds, shown.corners),
            (placed(AREA, frame.hole), rounded(frame.radius)),
            "where a lone pane would sit"
        );
        let unheaded = |_| WindowHeader::default();
        assert!(visible_panes(Vec::new(), AREA, unheaded).is_empty(), "none");
    }

    #[test]
    fn a_page_carries_the_room_its_header_leaves_for_the_window_button() {
        let room = WindowHeader {
            inset: 38.0,
            height: 42.0,
            close: true,
        };
        let holes = vec![hole((rect(0.0, 400.0), rect(0.0, 400.0)), 1.0)];
        let shown = visible_panes(holes, AREA, |_| room);
        assert_eq!(shown.first().map(|pane| pane.header), Some(room));
    }
}
