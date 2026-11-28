use layout::{PaneGroup, Presentation, Rect, Tab};
use protocol::PaneId;
use ui::Appearance;

use crate::geometry::chrome_context::ChromeContext;
use crate::geometry::corners::Corners;
use crate::geometry::pane_frame::{PaneFrame, ring_width};
use crate::host::pane_hole::PaneHole;
use crate::host::pane_source::PaneSource;

#[must_use]
pub fn pane_holes(
    tab: &Tab,
    content: Rect,
    chrome: ChromeContext,
) -> Vec<PaneHole> {
    framed_holes(tab, content, chrome)
        .into_iter()
        .map(|(_, hole)| hole)
        .collect()
}

fn framed_holes(
    tab: &Tab,
    content: Rect,
    chrome: ChromeContext,
) -> Vec<(PaneFrame, PaneHole)> {
    tab.leaves(content)
        .into_iter()
        .flat_map(|(rect, group)| {
            let frame = PaneFrame::new(rect, content, chrome);
            let shown = Presentation::of(group, frame.hole, chrome.side);
            holes_of(group, (&shown, &frame))
                .into_iter()
                .map(move |hole| (frame, hole))
        })
        .collect()
}

fn holes_of(
    group: &PaneGroup,
    (shown, frame): (&Presentation, &PaneFrame),
) -> Vec<PaneHole> {
    let hole = |pane: Option<&PaneId>, rect: Option<Rect>, card: Option<Rect>| {
        let placed = pane.cloned().zip(rect);
        placed.map(|placed| hole_at(placed, (card, frame)))
    };
    [
        hole(group.chat(), shown.chat, None),
        hole(group.active_tab(), shown.editor, shown.card),
    ]
    .into_iter()
    .flatten()
    .collect()
}

fn hole_at(
    (pane, rect): (PaneId, Rect),
    (card, frame): (Option<Rect>, &PaneFrame),
) -> PaneHole {
    let radius = card.map_or_else(
        || frame.inner_corners(rect),
        |card| foot_of(frame.card_corners(card)),
    );
    PaneHole { pane, rect, radius }
}

fn foot_of(card: Corners) -> Corners {
    Corners {
        bottom_left: card.bottom_left,
        bottom_right: card.bottom_right,
        ..Corners::default()
    }
}

#[must_use]
pub fn pane_holes_with(
    tab: &Tab,
    content: Rect,
    framing: (ChromeContext, Appearance),
    source: &dyn PaneSource,
) -> Vec<PaneHole> {
    let (chrome, appearance) = framing;
    let split = tab.group_count() > 1;
    let ring = f32::from(u8::from(split)) * ring_width(appearance);
    framed_holes(tab, content, chrome)
        .into_iter()
        .filter(|(_, hole)| !source.is_native(&hole.pane))
        .map(|(frame, hole)| frame.clear_of_ring(below_chrome(hole, source), ring))
        .collect()
}

fn below_chrome(
    hole: PaneHole,
    source: &dyn PaneSource,
) -> PaneHole {
    let strip = source
        .chrome_height(&hole.pane)
        .clamp(0.0, hole.rect.height);
    let rect = Rect {
        y: hole.rect.y + strip,
        height: hole.rect.height - strip,
        ..hole.rect
    };
    PaneHole {
        rect,
        radius: under_strip(hole.radius, strip),
        ..hole
    }
}

fn under_strip(
    radius: Corners,
    strip: f32,
) -> Corners {
    if strip <= 0.0 {
        return radius;
    }
    Corners {
        top_left: 0.0,
        top_right: 0.0,
        ..radius
    }
}

#[cfg(test)]
mod tests {
    use layout::{Edge, Rect};

    use super::*;
    use crate::geometry::sidebar_edge::SidebarEdge;
    use crate::test_support::{FakeSource, layout_of, pane_id};

    const CONTENT: Rect = Rect {
        x: 296.0,
        y: 43.0,
        width: 904.0,
        height: 757.0,
    };
    const CHROME: ChromeContext = ChromeContext {
        sidebar: SidebarEdge::Left,
        side: layout::SidebarSide::Left,
    };

    const LOOK: (ChromeContext, Appearance) = (CHROME, Appearance::Dark);

    fn rect_and_top_corners(hole: &PaneHole) -> (Rect, [f32; 2]) {
        let radius = hole.radius;
        (hole.rect, [radius.top_left, radius.top_right])
    }

    #[test]
    fn a_split_keeps_web_pages_off_the_ring_and_a_lone_pane_does_not() {
        let rect = |x, y, width, height| Rect {
            x,
            y,
            width,
            height,
        };
        let split = layout_of("a", &[("b", "a", Edge::Right)]);
        let lone = layout_of("a", &[]);
        let cases = [
            (
                &split,
                Appearance::Light,
                vec![
                    (rect(298.0, 45.0, 444.0, 755.0), [14.0, 14.0]),
                    (rect(754.0, 45.0, 446.0, 755.0), [14.0, 0.0]),
                ],
            ),
            (
                &split,
                Appearance::Dark,
                vec![
                    (rect(297.0, 44.0, 446.0, 756.0), [15.0, 15.0]),
                    (rect(753.0, 44.0, 447.0, 756.0), [15.0, 0.0]),
                ],
            ),
            (&lone, Appearance::Light, vec![(CONTENT, [16.0, 0.0])]),
        ];
        let source = FakeSource::starting_at_first_tab();
        for (layout, appearance, expected) in cases {
            let tab = layout.showing("").expect("tab");
            let holes = pane_holes_with(tab, CONTENT, (CHROME, appearance), &source);
            let seen: Vec<_> = holes.iter().map(rect_and_top_corners).collect();
            assert_eq!(seen, expected, "{appearance:?}");
        }
    }

    #[test]
    fn every_pane_gets_a_hole_inside_its_slot() {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let tab = layout.showing("").expect("tab");
        let holes = pane_holes(tab, CONTENT, CHROME);
        let slots = tab.layout(CONTENT);
        assert_eq!(holes.len(), 2, "two panes");
        for (hole, slot) in holes.iter().zip(&slots) {
            assert_eq!(hole.pane, slot.pane, "same order as the model");
            assert!(
                hole.rect.x >= slot.rect.x && hole.rect.y >= slot.rect.y,
                "inside top left"
            );
            assert!(hole.rect.width < slot.rect.width, "margins take space");
        }
    }

    #[test]
    fn a_web_view_rounds_only_the_corners_it_shares_with_its_pane_s_frame() {
        let corners = |top_left, top_right, bottom_left, bottom_right| Corners {
            top_left,
            top_right,
            bottom_left,
            bottom_right,
        };
        let radii = |layout: &layout::Layout, source: &FakeSource| {
            let tab = layout.showing("").expect("tab");
            let holes = pane_holes_with(tab, CONTENT, LOOK, source);
            holes.iter().map(|hole| hole.radius).collect::<Vec<_>>()
        };
        let plain = FakeSource::starting_at_first_tab();
        let side_by_side = layout_of("a", &[("b", "a", Edge::Right)]);
        assert_eq!(
            radii(&side_by_side, &plain),
            [corners(15.0, 15.0, 0.0, 0.0), corners(15.0, 0.0, 0.0, 0.0)]
        );
        let mut split = layout_of("a", &[]);
        crate::test_support::open_tab(&mut split, "t1");
        assert_eq!(
            radii(&split, &plain),
            [corners(16.0, 0.0, 0.0, 0.0), corners(0.0, 0.0, 16.0, 16.0)],
            "the chat keeps the left corner, the editor rounds the foot of its card"
        );
    }

    #[test]
    fn a_lone_pane_hole_is_the_whole_content() {
        let layout = layout_of("a", &[]);
        let tab = layout.showing("").expect("tab");
        let holes = pane_holes(tab, CONTENT, CHROME);
        assert_eq!(
            holes.first().map(|hole| (hole.pane.clone(), hole.rect)),
            Some((pane_id("a"), CONTENT))
        );
    }

    struct Case {
        name: &'static str,
        native: &'static [&'static str],
        chrome: &'static [(&'static str, f32)],
        panes: &'static [&'static str],
        shift_on_b: f32,
    }

    const CASES: &[Case] = &[
        Case {
            name: "a source with nothing special leaves both holes whole",
            native: &[],
            chrome: &[],
            panes: &["a", "b"],
            shift_on_b: 0.0,
        },
        Case {
            name: "a native pane gets no hole",
            native: &["a"],
            chrome: &[],
            panes: &["b"],
            shift_on_b: 0.0,
        },
        Case {
            name: "a chrome strip starts the hole under it, not under the ring and then the strip",
            native: &[],
            chrome: &[("b", 40.0)],
            panes: &["a", "b"],
            shift_on_b: 39.0,
        },
    ];

    fn source_of(case: &Case) -> FakeSource {
        let source = case
            .native
            .iter()
            .fold(FakeSource::starting_at_first_tab(), |source, name| {
                source.native(pane_id(name))
            });
        case.chrome.iter().fold(source, |source, (name, height)| {
            source.with_chrome(pane_id(name), *height)
        })
    }

    fn shift_between(
        plain: &PaneHole,
        moved: &PaneHole,
    ) -> (f32, f32) {
        (
            moved.rect.y - plain.rect.y,
            plain.rect.height - moved.rect.height,
        )
    }

    #[test]
    fn the_source_decides_which_panes_get_a_hole_and_where_it_starts() {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let tab = layout.showing("").expect("tab");
        let unchanged = FakeSource::starting_at_first_tab();
        let plain = pane_holes_with(tab, CONTENT, LOOK, &unchanged);
        for case in CASES {
            let holes = pane_holes_with(tab, CONTENT, LOOK, &source_of(case));
            let panes: Vec<_> = holes.iter().map(|hole| hole.pane.clone()).collect();
            let expected: Vec<_> = case.panes.iter().map(|name| pane_id(name)).collect();
            assert_eq!(panes, expected, "{}", case.name);
            let b = holes.iter().find(|hole| hole.pane == pane_id("b"));
            let unshifted = &plain[1];
            let shifted = b.map(|hole| shift_between(unshifted, hole));
            assert_eq!(
                shifted,
                Some((case.shift_on_b, case.shift_on_b)),
                "{}",
                case.name
            );
        }
    }

    #[test]
    fn a_chat_and_its_active_editor_tab_each_get_a_hole_the_tab_below_its_tab_bar() {
        let mut layout = layout_of("a", &[]);
        for name in ["t1", "t2"] {
            crate::test_support::open_tab(&mut layout, name);
        }
        let tab = layout.showing("").expect("tab");
        let holes = pane_holes(tab, CONTENT, CHROME);
        let lone = pane_holes(
            layout_of("a", &[]).showing("").expect("tab"),
            CONTENT,
            CHROME,
        );
        let panes: Vec<_> = holes.iter().map(|hole| hole.pane.clone()).collect();
        assert_eq!(
            panes,
            [pane_id("a"), pane_id("t2")],
            "the chat and the active tab"
        );
        let (chat, editor) = (holes[0].rect, holes[1].rect);
        assert!(chat.width < lone[0].rect.width, "the chat shares the group");
        assert!(editor.x > chat.x + chat.width, "the editor past the sash");
        assert_eq!(
            editor.y - chat.y,
            layout::IDE_INSET + layout::TOP_ROW_HEIGHT,
            "below the tab bar of the inset card"
        );
    }

    #[test]
    fn a_closed_sidebar_docked_on_the_right_keeps_the_chat_on_the_right() {
        let mut layout = layout_of("a", &[]);
        crate::test_support::open_tab(&mut layout, "t1");
        let tab = layout.showing("").expect("tab");
        let chrome = ChromeContext {
            sidebar: SidebarEdge::Closed,
            side: layout::SidebarSide::Right,
        };
        let holes = pane_holes(tab, CONTENT, chrome);
        assert!(
            holes[0].rect.x > holes[1].rect.x,
            "the chat right of the editor: {holes:?}"
        );
    }
}
