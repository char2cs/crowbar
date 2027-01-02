use layout::Rect;
use layoutview::PaneHole;
use panehost::{Covered, Overlays, VisiblePane};
use protocol::WindowHeader;
use webview::Bounds;

use crate::shell::window::frame::pixels;
use ui::single_precision;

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
            keyboard: None,
            opacity: hole.opacity,
            pane: hole.pane,
            panel: None,
            modal: None,
            ground: panehost::Ground::Window,
        })
        .collect()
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
    use layoutview::Corners;
    use protocol::PaneId;

    use super::*;

    const AREA: Bounds = Bounds {
        x: 294.0,
        y: 42.0,
        width: 800.0,
        height: 600.0,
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

    fn shown(
        page: Rect,
        clip: Rect,
        opacity: f32,
    ) -> VisiblePane {
        let across = |part: Rect| Bounds {
            x: AREA.x + f64::from(part.x),
            y: AREA.y + f64::from(part.y),
            width: f64::from(part.width),
            height: f64::from(part.height),
        };
        VisiblePane {
            pane: PaneId::new("p1").unwrap(),
            page: across(page),
            bounds: across(clip),
            corners: rounded(Corners::default()),
            keyboard: None,
            opacity,
            header: WindowHeader::default(),
            panel: None,
            modal: None,
            ground: panehost::Ground::Window,
        }
    }

    #[test]
    fn a_hole_places_its_page_and_its_clip_inside_the_area_in_window_coordinates() {
        let cases = [
            (rect(0.0, 400.0), rect(0.0, 400.0), 1.0),
            (rect(500.0, 400.0), rect(500.0, 300.0), 0.0),
        ];
        for (page, clip, opacity) in cases {
            let holes = vec![hole((page, clip), opacity)];
            let seen = visible_panes(holes, AREA, |_| WindowHeader::default());
            assert_eq!(seen, [shown(page, clip, opacity)], "{page:?}");
        }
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
