use layout::{PaneGroup, Rect, SASH_THICKNESS, Tab};
use ui::stroke;

use crate::geometry::chrome_context::ChromeContext;
use crate::geometry::corners::Corners;
use crate::geometry::pane_frame::PaneFrame;
use crate::host::pane_hole::PaneHole;
use crate::host::pane_source::PaneSource;
use crate::layout_view::pane::pane_ground::within;
use crate::layout_view::swipe::laid_group::LaidGroup;

type Laying<'a> = &'a dyn Fn(&PaneGroup, &PaneFrame) -> LaidGroup;

pub(crate) fn holes_in(
    tab: &Tab,
    (content, chrome): (Rect, ChromeContext),
    parts: (&dyn PaneSource, Laying<'_>),
) -> Vec<PaneHole> {
    let split = tab.group_count() > 1;
    let ring = f32::from(u8::from(split)) * f32::from(stroke::HAIRLINE);
    let (source, laid) = parts;
    let leaves = tab.leaves(content).into_iter();
    leaves
        .flat_map(|(rect, group)| {
            let frame = PaneFrame::new(rect, content, chrome);
            let holes = holes_of(group, &laid(group, &frame), (&frame, ring));
            web_only(holes, (&frame, ring), source)
        })
        .collect()
}

fn web_only(
    holes: Vec<(PaneHole, Option<Rect>)>,
    (frame, ring): (&PaneFrame, f32),
    source: &dyn PaneSource,
) -> Vec<PaneHole> {
    let seated = |(hole, page): (PaneHole, Option<Rect>)| {
        let hole = below_chrome(hole, source);
        let rect = page.map_or(hole.rect, |page| hole.rect.overlap(page));
        frame.clear_of_ring(PaneHole { rect, ..hole }, ring)
    };
    let web = holes.into_iter();
    web.filter(|(hole, _)| !source.is_native(&hole.pane))
        .map(seated)
        .collect()
}

fn holes_of(
    group: &PaneGroup,
    laid: &LaidGroup,
    (frame, ring): (&PaneFrame, f32),
) -> Vec<(PaneHole, Option<Rect>)> {
    let inner = Some(frame.within_ring(ring));
    let chat = chat_hole(group, laid, frame).map(|hole| (hole, inner));
    let editor = editor_hole(group, laid, (frame, ring));
    chat.into_iter().chain(editor).collect()
}

fn chat_hole(
    group: &PaneGroup,
    laid: &LaidGroup,
    frame: &PaneFrame,
) -> Option<PaneHole> {
    let pane = group.chat()?.clone();
    let rect = within(laid.shown.chat?, frame.hole);
    let clip = within(laid.chat_clip?, frame.hole);
    Some(PaneHole {
        pane,
        rect,
        clip,
        radius: frame.inner_corners(beside_edges(clip, frame.hole)),
        opacity: laid.chat_opacity,
    })
}

// A chat centred beside its card stands a sash off the pane's edge; its page
// keeps that edge's corner, which still falls inside the pane's rounding.
fn beside_edges(
    clip: Rect,
    hole: Rect,
) -> Rect {
    let within = |gap: f32| (0.0..=SASH_THICKNESS).contains(&gap);
    let (end, hole_end) = (clip.x + clip.width, hole.x + hole.width);
    let x = if within(clip.x - hole.x) {
        hole.x
    } else {
        clip.x
    };
    let right = if within(hole_end - end) {
        hole_end
    } else {
        end
    };
    Rect {
        x,
        width: right - x,
        ..clip
    }
}

fn editor_hole(
    group: &PaneGroup,
    laid: &LaidGroup,
    (frame, ring): (&PaneFrame, f32),
) -> Option<(PaneHole, Option<Rect>)> {
    let pane = group.active_tab()?.clone();
    let at = within(laid.shown.editor?, frame.hole);
    let held = |card: Option<Rect>| card.map(|card| within(card, frame.hole));
    let seen = within(laid.editor_seen()?, frame.hole);
    let (rect, bounds) = editor_page(at, held(laid.page_card), (frame, ring));
    let radius = where_cut(
        radius_under((seen, held(laid.shown.card)), frame),
        seen,
        frame,
    );
    let hole = PaneHole {
        pane,
        rect,
        clip: seen,
        radius,
        opacity: 1.0,
    };
    Some((hole, bounds))
}

fn editor_page(
    at: Rect,
    card: Option<Rect>,
    (frame, ring): (&PaneFrame, f32),
) -> (Rect, Option<Rect>) {
    let Some(card) = card else {
        return (at, Some(frame.within_ring(ring)));
    };
    if !frame.filled_by(card) {
        return (at, None);
    }
    let (left, right) = (frame.ring.left * ring, frame.ring.right * ring);
    let page = Rect {
        x: at.x + left,
        width: (at.width - left - right).max(0.0),
        height: (at.height - frame.ring.bottom * ring).max(0.0),
        ..at
    };
    (page, None)
}

fn where_cut(
    radius: Corners,
    at: Rect,
    frame: &PaneFrame,
) -> Corners {
    let shown = at.overlap(frame.outer);
    let pane = frame.inner_corners(shown);
    let mut cut = radius;
    if shown.x > at.x {
        (cut.top_left, cut.bottom_left) = (pane.top_left, pane.bottom_left);
    }
    if shown.x + shown.width < at.x + at.width {
        (cut.top_right, cut.bottom_right) = (pane.top_right, pane.bottom_right);
    }
    cut
}

pub(crate) fn radius_under(
    (rect, card): (Rect, Option<Rect>),
    frame: &PaneFrame,
) -> Corners {
    card.map_or_else(
        || frame.inner_corners(rect),
        |card| foot_of(frame.card_corners(card)),
    )
}

fn foot_of(card: Corners) -> Corners {
    Corners {
        bottom_left: card.bottom_left,
        bottom_right: card.bottom_right,
        ..Corners::default()
    }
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
    let clip = hole.clip.overlap(Rect {
        y: rect.y,
        height: (hole.clip.y + hole.clip.height - rect.y).max(0.0),
        ..hole.clip
    });
    PaneHole {
        rect,
        clip,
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
    use crate::test_support::{FakeSource, layout_of, pane_id, resting_holes};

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
                vec![
                    (rect(297.0, 44.0, 446.0, 756.0), [15.0, 15.0]),
                    (rect(753.0, 44.0, 447.0, 756.0), [15.0, 0.0]),
                ],
            ),
            (&lone, vec![(CONTENT, [16.0, 0.0])]),
        ];
        let source = FakeSource::starting_at_first_tab();
        for (layout, expected) in cases {
            let tab = layout.showing("").expect("tab");
            let holes = resting_holes(tab, (CONTENT, CHROME), &source);
            let seen: Vec<_> = holes.iter().map(rect_and_top_corners).collect();
            assert_eq!(seen, expected);
        }
    }

    #[test]
    fn every_pane_gets_a_hole_inside_its_slot() {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let tab = layout.showing("").expect("tab");
        let holes = resting_holes(tab, (CONTENT, CHROME), &FakeSource::starting_at_first_tab());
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
            let holes = resting_holes(tab, (CONTENT, CHROME), source);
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
        let holes = resting_holes(tab, (CONTENT, CHROME), &FakeSource::starting_at_first_tab());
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
        let plain = resting_holes(tab, (CONTENT, CHROME), &unchanged);
        for case in CASES {
            let holes = resting_holes(tab, (CONTENT, CHROME), &source_of(case));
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
        let holes = resting_holes(tab, (CONTENT, CHROME), &FakeSource::starting_at_first_tab());
        let lone = resting_holes(
            layout_of("a", &[]).showing("").expect("tab"),
            (CONTENT, CHROME),
            &FakeSource::starting_at_first_tab(),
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
        let holes = resting_holes(tab, (CONTENT, chrome), &FakeSource::starting_at_first_tab());
        assert!(
            holes[0].rect.x > holes[1].rect.x,
            "the chat right of the editor: {holes:?}"
        );
    }
}
