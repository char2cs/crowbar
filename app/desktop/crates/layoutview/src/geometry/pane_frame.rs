use layout::Rect;

use crate::geometry::chrome::chrome_context::ChromeContext;
use crate::geometry::chrome::insets::Insets;
use crate::geometry::corners::Corners;
use crate::geometry::edge_contact::{EdgeContact, near};
use crate::host::pane::pane_hole::PaneHole;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct PaneFrame {
    pub outer: Rect,
    pub ring: Insets,
    pub radius: Corners,
    pub hole: Rect,
}

impl PaneFrame {
    #[must_use]
    pub fn new(
        slot: Rect,
        content: Rect,
        chrome: ChromeContext,
    ) -> Self {
        let contact = EdgeContact::of(slot, content, chrome);
        let outer = shrink(snapped(slot, content), contact.margin);
        Self {
            outer,
            ring: contact.ring,
            radius: contact.radius,
            hole: outer,
        }
    }
}

impl PaneFrame {
    #[must_use]
    pub fn inner_corners(
        &self,
        rect: Rect,
    ) -> Corners {
        let near = |a: f32, b: f32| (a - b).abs() < 0.5;
        let left = near(rect.x, self.hole.x);
        let top = near(rect.y, self.hole.y);
        let right = near(rect.x + rect.width, self.hole.x + self.hole.width);
        let bottom = near(rect.y + rect.height, self.hole.y + self.hole.height);
        let radius = self.radius;
        let shared = |outer: Option<f32>| outer.unwrap_or_default();
        Corners {
            top_left: shared((top && left).then_some(radius.top_left)),
            top_right: shared((top && right).then_some(radius.top_right)),
            bottom_left: shared((bottom && left).then_some(radius.bottom_left)),
            bottom_right: shared((bottom && right).then_some(radius.bottom_right)),
        }
    }

    pub(crate) fn under_tabs(
        mut self,
        (slot, content): (Rect, Rect),
        (left, right): (f32, f32),
    ) -> Self {
        let near = |a: f32, b: f32| (a - b).abs() < 0.5;
        if !near(slot.y, content.y) {
            return self;
        }
        if near(slot.x, content.x) {
            self.radius.top_left *= 1.0 - left;
        }
        if near(slot.x + slot.width, content.x + content.width) {
            self.radius.top_right *= 1.0 - right;
        }
        self
    }

    pub(crate) fn local(&self) -> Rect {
        Rect {
            x: 0.0,
            y: 0.0,
            ..self.hole
        }
    }

    pub(crate) fn within_ring(
        &self,
        width: f32,
    ) -> Rect {
        let ring = Insets {
            left: self.ring.left * width,
            top: self.ring.top * width,
            right: self.ring.right * width,
            bottom: self.ring.bottom * width,
        };
        shrink(self.outer, ring)
    }

    pub(crate) fn clear_of_ring(
        &self,
        hole: PaneHole,
        width: f32,
    ) -> PaneHole {
        let clip = hole.clip.overlap(self.within_ring(width));
        let radius = inside_ring(hole.radius, (hole.clip, clip), width);
        PaneHole {
            clip,
            radius,
            ..hole
        }
    }

    pub(crate) fn filled_by(
        &self,
        card: Rect,
    ) -> bool {
        let near = |a: f32, b: f32| (a - b).abs() < 0.5;
        near(card.width, self.hole.width) && near(card.height, self.hole.height)
    }

    pub(crate) fn card_at_home(
        &self,
        card: Rect,
    ) -> Rect {
        if self.filled_by(card) {
            return self.hole;
        }
        card
    }

    pub(crate) fn card_corners(
        &self,
        card: Rect,
    ) -> Corners {
        if card == self.hole {
            return self.inner_corners(card);
        }
        let all = f32::from(ui::radius::PANE) - layout::IDE_INSET;
        Corners {
            top_left: all,
            top_right: all,
            bottom_left: all,
            bottom_right: all,
        }
    }
}

fn inside_ring(
    radius: Corners,
    (before, after): (Rect, Rect),
    width: f32,
) -> Corners {
    let left = after.x > before.x;
    let top = after.y > before.y;
    let right = after.x + after.width < before.x + before.width;
    let bottom = after.y + after.height < before.y + before.height;
    let within = |corner: f32, (a, b): (bool, bool)| {
        let by = f32::from(u8::from(a || b)) * width;
        (corner - by).max(0.0)
    };
    Corners {
        top_left: within(radius.top_left, (top, left)),
        top_right: within(radius.top_right, (top, right)),
        bottom_left: within(radius.bottom_left, (bottom, left)),
        bottom_right: within(radius.bottom_right, (bottom, right)),
    }
}

fn snapped(
    rect: Rect,
    content: Rect,
) -> Rect {
    let (left, top) = (rect.x.round(), rect.y.round());
    let (far, end) = (rect.x + rect.width, content.x + content.width);
    let right = near(far, end).then_some(end);
    let right = right.unwrap_or_else(|| far.round());
    Rect {
        x: left,
        y: top,
        width: right - left,
        height: (rect.y + rect.height).round() - top,
    }
}

fn shrink(
    rect: Rect,
    by: Insets,
) -> Rect {
    Rect {
        x: rect.x + by.left,
        y: rect.y + by.top,
        width: (rect.width - by.left - by.right).max(0.0),
        height: (rect.height - by.top - by.bottom).max(0.0),
    }
}

#[cfg(test)]
mod tests {
    use layout::Rect;

    use super::*;
    use crate::geometry::chrome::sidebar_edge::SidebarEdge;

    const CONTENT: Rect = Rect {
        x: 296.0,
        y: 43.0,
        width: 904.0,
        height: 757.0,
    };
    const LEFT_HALF: Rect = Rect {
        x: 296.0,
        y: 43.0,
        width: 449.0,
        height: 757.0,
    };
    const RIGHT_HALF: Rect = Rect {
        x: 751.0,
        y: 43.0,
        width: 449.0,
        height: 757.0,
    };
    const TOP_HALF: Rect = Rect {
        x: 296.0,
        y: 43.0,
        width: 904.0,
        height: 375.0,
    };
    const SIDEBAR_LEFT: ChromeContext = ChromeContext {
        sidebar: SidebarEdge::Left,
        side: layout::SidebarSide::Left,
        corner: None,
    };
    const CLOSED: ChromeContext = ChromeContext {
        sidebar: SidebarEdge::Closed,
        side: layout::SidebarSide::Left,
        corner: None,
    };
    const SIDEBAR_RIGHT: ChromeContext = ChromeContext {
        sidebar: SidebarEdge::Right,
        side: layout::SidebarSide::Right,
        corner: None,
    };

    struct Case {
        name: &'static str,
        slot: Rect,
        chrome: ChromeContext,
        ring: [f32; 4],
        corners: [f32; 4],
    }

    const CASES: &[Case] = &[
        Case {
            name: "a lone pane with the sidebar open rings its top and left and rounds one corner",
            slot: CONTENT,
            chrome: SIDEBAR_LEFT,
            ring: [1.0, 1.0, 0.0, 0.0],
            corners: [16.0, 0.0, 0.0, 0.0],
        },
        Case {
            name: "a collapsed sidebar leaves no left ring side and no round corner",
            slot: CONTENT,
            chrome: CLOSED,
            ring: [0.0, 1.0, 0.0, 0.0],
            corners: [0.0; 4],
        },
        Case {
            name: "the left pane of a split rounds both top corners and rings its right",
            slot: LEFT_HALF,
            chrome: SIDEBAR_LEFT,
            ring: [1.0, 1.0, 1.0, 0.0],
            corners: [16.0, 16.0, 0.0, 0.0],
        },
        Case {
            name: "the right pane of a split has no right edge",
            slot: RIGHT_HALF,
            chrome: SIDEBAR_LEFT,
            ring: [1.0, 1.0, 0.0, 0.0],
            corners: [16.0, 0.0, 0.0, 0.0],
        },
        Case {
            name: "a pane above another rings its bottom and rounds its bottom corner",
            slot: TOP_HALF,
            chrome: SIDEBAR_LEFT,
            ring: [1.0, 1.0, 0.0, 1.0],
            corners: [16.0, 0.0, 16.0, 0.0],
        },
        Case {
            name: "a sidebar on the right mirrors the ring",
            slot: CONTENT,
            chrome: SIDEBAR_RIGHT,
            ring: [0.0, 1.0, 1.0, 0.0],
            corners: [0.0, 16.0, 0.0, 0.0],
        },
    ];

    struct Margin {
        name: &'static str,
        slot: Rect,
        chrome: ChromeContext,
        measure: fn(&PaneFrame) -> f32,
        expected: f32,
    }

    const MARGINS: &[Margin] = &[
        Margin {
            name: "no top margin at the content top",
            slot: CONTENT,
            chrome: SIDEBAR_LEFT,
            measure: |frame| frame.outer.y,
            expected: 43.0,
        },
        Margin {
            name: "1px right margin of the left pane",
            slot: LEFT_HALF,
            chrome: SIDEBAR_LEFT,
            measure: |frame| frame.outer.width,
            expected: 448.0,
        },
        Margin {
            name: "1px left margin of the right pane",
            slot: RIGHT_HALF,
            chrome: SIDEBAR_LEFT,
            measure: |frame| frame.outer.x,
            expected: 752.0,
        },
        Margin {
            name: "1px bottom margin of the upper pane",
            slot: TOP_HALF,
            chrome: SIDEBAR_LEFT,
            measure: |frame| frame.outer.height,
            expected: 374.0,
        },
    ];

    fn corners(frame: &PaneFrame) -> [f32; 4] {
        let radius = frame.radius;
        [
            radius.top_left,
            radius.top_right,
            radius.bottom_left,
            radius.bottom_right,
        ]
    }

    fn sides(frame: &PaneFrame) -> [f32; 4] {
        let ring = frame.ring;
        [ring.left, ring.top, ring.right, ring.bottom]
    }

    #[test]
    fn the_ring_and_corners_follow_where_the_slot_touches_the_window() {
        for case in CASES {
            let frame = PaneFrame::new(case.slot, CONTENT, case.chrome);
            assert_eq!(sides(&frame), case.ring, "{}: ring", case.name);
            assert_eq!(corners(&frame), case.corners, "{}: corners", case.name);
        }
    }

    #[test]
    fn margins_shrink_the_slot_to_the_pane_box() {
        for case in MARGINS {
            let frame = PaneFrame::new(case.slot, CONTENT, case.chrome);
            assert_eq!((case.measure)(&frame), case.expected, "{}", case.name);
        }
    }

    #[test]
    fn a_split_on_half_pixels_puts_each_pane_on_whole_pixels() {
        let left = Rect {
            width: 449.5,
            ..LEFT_HALF
        };
        let right = Rect {
            x: 751.5,
            width: 448.5,
            ..RIGHT_HALF
        };
        let (left, right) = (
            PaneFrame::new(left, CONTENT, SIDEBAR_LEFT),
            PaneFrame::new(right, CONTENT, SIDEBAR_LEFT),
        );
        let whole = |value: f32| value.fract() == 0.0;
        for frame in [left, right] {
            let edges = [frame.outer.x, frame.outer.width];
            assert!(edges.into_iter().all(whole), "{frame:?}");
        }
        assert_eq!(
            (left.outer.x + left.outer.width, right.outer.x),
            (745.0, 753.0),
            "the sash and a margin on each side of it"
        );
    }

    #[test]
    fn only_the_panes_at_the_content_s_right_end_on_its_fraction_of_a_pixel() {
        let content = Rect {
            width: 904.5,
            ..CONTENT
        };
        let right = Rect {
            width: 449.5,
            ..RIGHT_HALF
        };
        let end = |slot| {
            let frame = PaneFrame::new(slot, content, SIDEBAR_RIGHT);
            frame.outer.x + frame.outer.width
        };
        let cases = [(content, 1200.5), (right, 1200.5), (LEFT_HALF, 744.0)];
        for (slot, expected) in cases {
            assert_eq!(end(slot), expected, "{slot:?}");
        }
    }

    #[test]
    fn a_pane_beside_a_left_sidebar_rounds_only_its_top_left_corner() {
        let frame = PaneFrame::new(CONTENT, CONTENT, SIDEBAR_LEFT);
        assert_eq!(corners(&frame), [16.0, 0.0, 0.0, 0.0]);
        assert_eq!(frame.outer, CONTENT, "the whole slot");
        assert_eq!(frame.hole, frame.outer, "no border inside it");
    }

    #[test]
    fn split_panes_round_both_top_corners_between_them_and_keep_1px_margins() {
        let left = PaneFrame::new(LEFT_HALF, CONTENT, SIDEBAR_LEFT);
        let right = PaneFrame::new(RIGHT_HALF, CONTENT, SIDEBAR_LEFT);
        assert_eq!(corners(&left), [16.0, 16.0, 0.0, 0.0], "left pane");
        assert_eq!(corners(&right), [16.0, 0.0, 0.0, 0.0], "right pane");
        let between = (
            LEFT_HALF.x + LEFT_HALF.width - (left.outer.x + left.outer.width),
            right.outer.x - RIGHT_HALF.x,
        );
        assert_eq!(between, (1.0, 1.0), "a margin each");
    }

    #[test]
    fn a_card_inset_from_the_pane_rounds_concentrically_with_it() {
        let frame = PaneFrame::new(CONTENT, CONTENT, SIDEBAR_LEFT);
        let inset = Rect {
            x: frame.hole.x + 8.0,
            ..frame.hole
        };
        let cases = [
            (frame.hole, [16.0, 0.0, 0.0, 0.0]),
            (inset, [8.0, 8.0, 8.0, 8.0]),
        ];
        let rounded = |card| PaneFrame {
            radius: frame.card_corners(card),
            ..frame
        };
        for (card, expected) in cases {
            assert_eq!(corners(&rounded(card)), expected, "{card:?}");
        }
    }
}
