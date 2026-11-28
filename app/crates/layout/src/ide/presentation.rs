pub(crate) mod editor_view;
pub(crate) mod sidebar_side;
pub(crate) mod view_mode;

use crate::ide::pane_group::PaneGroup;
use crate::ide::pane_group::ide_spread::IdeSpread;
use crate::ide::presentation::sidebar_side::SidebarSide;
use crate::ide::presentation::view_mode::ViewMode;
use crate::tree::axis::Axis;
use crate::tree::edge::Edge;
use crate::tree::geometry::rect::Rect;
use crate::tree::split_node::SASH_THICKNESS;
use crate::tree::split_node_place::divide;

pub const TOP_ROW_HEIGHT: f32 = 42.0;
pub const IDE_INSET: f32 = 8.0;

const CHAT_MIN_BESIDE: f32 = 340.0;
const CHAT_MIN_STACKED: f32 = 160.0;

pub const COVER_BELOW: f32 = 700.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Presentation {
    pub mode: ViewMode,
    pub chat_header: Option<Rect>,
    pub tab_bar: Option<Rect>,
    pub chat: Option<Rect>,
    pub sash: Option<Rect>,
    pub editor: Option<Rect>,
    pub card: Option<Rect>,
}

impl Presentation {
    #[must_use]
    pub fn of(
        group: &PaneGroup,
        area: Rect,
        side: SidebarSide,
    ) -> Self {
        let mode = mode_of(group, area);
        if group.chat().is_none() {
            return Self::filled(mode, area);
        }
        let chat_covers = mode == ViewMode::Cover && group.chat_selected();
        if !group.editor_open() || chat_covers {
            return Self::chat_only(mode, area);
        }
        if mode == ViewMode::Cover {
            return Self::carded(mode, covering(area));
        }
        Self::together(mode, area, side, group.chat_share())
    }

    #[must_use]
    pub fn chat_share_for(
        mode: ViewMode,
        area: Rect,
        wanted: f32,
    ) -> f32 {
        let (total, min) = match mode {
            ViewMode::Stacked => (area.height, CHAT_MIN_STACKED),
            ViewMode::SideBySide | ViewMode::Cover => (area.width, CHAT_MIN_BESIDE),
        };
        let room = (total - SASH_THICKNESS).max(0.0);
        if room < 2.0 * min {
            return 0.5;
        }
        wanted.clamp(min, room - min) / room
    }

    fn filled(
        mode: ViewMode,
        area: Rect,
    ) -> Self {
        Self {
            mode,
            chat_header: None,
            tab_bar: None,
            chat: None,
            sash: None,
            editor: Some(area),
            card: None,
        }
    }

    fn carded(
        mode: ViewMode,
        card: Rect,
    ) -> Self {
        let (row, rest) = cut_top(card, TOP_ROW_HEIGHT);
        Self {
            tab_bar: Some(row),
            card: Some(card),
            ..Self::filled(mode, rest)
        }
    }

    fn chat_only(
        mode: ViewMode,
        area: Rect,
    ) -> Self {
        let (row, _) = cut_top(area, TOP_ROW_HEIGHT);
        Self {
            mode,
            chat_header: Some(row),
            tab_bar: None,
            chat: Some(area),
            sash: None,
            editor: None,
            card: None,
        }
    }

    fn together(
        mode: ViewMode,
        area: Rect,
        side: SidebarSide,
        chat_share: f32,
    ) -> Self {
        if mode == ViewMode::SideBySide && side == SidebarSide::Right {
            let parts = divide(area, Axis::Horizontal, 1.0 - chat_share);
            let card = lifted(parts.first, Some(Edge::Right));
            return Self::split(mode, parts.second, parts.sash, card);
        }
        let (axis, toward_chat) = match mode {
            ViewMode::Stacked => (Axis::Vertical, Edge::Top),
            ViewMode::SideBySide | ViewMode::Cover => (Axis::Horizontal, Edge::Left),
        };
        let parts = divide(area, axis, chat_share);
        let card = lifted(parts.second, Some(toward_chat));
        Self::split(mode, parts.first, parts.sash, card)
    }

    fn split(
        mode: ViewMode,
        chat: Rect,
        sash: Rect,
        card: Rect,
    ) -> Self {
        Self {
            chat: Some(chat),
            sash: Some(sash),
            ..Self::carded(mode, card)
        }
    }
}

fn mode_of(
    group: &PaneGroup,
    area: Rect,
) -> ViewMode {
    if group.spread == IdeSpread::Cover || area.width < COVER_BELOW {
        return ViewMode::Cover;
    }
    if area.height > area.width {
        return ViewMode::Stacked;
    }
    ViewMode::SideBySide
}

fn covering(area: Rect) -> Rect {
    if area.width < COVER_BELOW {
        return area;
    }
    lifted(area, None)
}

fn lifted(
    area: Rect,
    flush: Option<Edge>,
) -> Rect {
    let gap = |edge| f32::from(flush != Some(edge)) * IDE_INSET;
    let (left, top) = (gap(Edge::Left), gap(Edge::Top));
    Rect {
        x: area.x + left,
        y: area.y + top,
        width: (area.width - left - gap(Edge::Right)).max(0.0),
        height: (area.height - top - gap(Edge::Bottom)).max(0.0),
    }
}

fn cut_top(
    area: Rect,
    height: f32,
) -> (Rect, Rect) {
    let height = height.min(area.height);
    let row = Rect { height, ..area };
    let rest = Rect {
        y: area.y + height,
        height: area.height - height,
        ..area
    };
    (row, rest)
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, PaneState, PaneTypeId, Params};

    use super::*;
    use crate::ide::pane_group::ide_spread::IdeSpread;
    use crate::layout::tab::pane_instance::PaneInstance;

    const fn at(
        (x, y): (f32, f32),
        (width, height): (f32, f32),
    ) -> Rect {
        Rect {
            x,
            y,
            width,
            height,
        }
    }

    fn chat() -> PaneGroup {
        PaneGroup::holding(&PaneInstance {
            pane_id: PaneId::new("c").unwrap(),
            type_id: PaneTypeId::new(PaneTypeId::CHAT).unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        })
    }

    fn with_tab() -> PaneGroup {
        let mut group = chat();
        group.insert(PaneId::new("t").unwrap(), None).unwrap();
        group
    }

    fn chat_picked() -> PaneGroup {
        PaneGroup {
            chat_selected: true,
            ..with_tab()
        }
    }

    fn editor_closed() -> PaneGroup {
        PaneGroup {
            editor_open: false,
            ..chat_picked()
        }
    }

    fn spread_to_cover() -> PaneGroup {
        PaneGroup {
            spread: IdeSpread::Cover,
            ..with_tab()
        }
    }

    fn settings() -> PaneGroup {
        PaneGroup::single(PaneId::new("s").unwrap())
    }

    struct Case {
        name: &'static str,
        group: fn() -> PaneGroup,
        size: (f32, f32),
        side: SidebarSide,
        expected: Presentation,
    }

    const NOTHING: Presentation = Presentation {
        mode: ViewMode::SideBySide,
        chat_header: None,
        tab_bar: None,
        chat: None,
        sash: None,
        editor: None,
        card: None,
    };

    const CASES: &[Case] = &[
        Case {
            name: "a lone chat fills the group under its own header",
            group: chat,
            size: (1200.0, 800.0),
            side: SidebarSide::Left,
            expected: Presentation {
                chat_header: Some(at((0.0, 0.0), (1200.0, TOP_ROW_HEIGHT))),
                chat: Some(at((0.0, 0.0), (1200.0, 800.0))),
                ..NOTHING
            },
        },
        Case {
            name: "wide: the chat beside a left sidebar, the editor under its tab bar",
            group: with_tab,
            size: (1206.0, 800.0),
            side: SidebarSide::Left,
            expected: Presentation {
                chat: Some(at((0.0, 0.0), (600.0, 800.0))),
                sash: Some(at((600.0, 0.0), (6.0, 800.0))),
                card: Some(at((606.0, 8.0), (592.0, 784.0))),
                tab_bar: Some(at((606.0, 8.0), (592.0, TOP_ROW_HEIGHT))),
                editor: Some(at((606.0, 50.0), (592.0, 742.0))),
                ..NOTHING
            },
        },
        Case {
            name: "wide: the chat beside a right sidebar",
            group: with_tab,
            size: (1206.0, 800.0),
            side: SidebarSide::Right,
            expected: Presentation {
                card: Some(at((8.0, 8.0), (592.0, 784.0))),
                tab_bar: Some(at((8.0, 8.0), (592.0, TOP_ROW_HEIGHT))),
                editor: Some(at((8.0, 50.0), (592.0, 742.0))),
                sash: Some(at((600.0, 0.0), (6.0, 800.0))),
                chat: Some(at((606.0, 0.0), (600.0, 800.0))),
                ..NOTHING
            },
        },
        Case {
            name: "tall: the chat stacked on top whatever the sidebar side",
            group: with_tab,
            size: (800.0, 1206.0),
            side: SidebarSide::Right,
            expected: Presentation {
                mode: ViewMode::Stacked,
                chat: Some(at((0.0, 0.0), (800.0, 600.0))),
                sash: Some(at((0.0, 600.0), (800.0, 6.0))),
                card: Some(at((8.0, 606.0), (784.0, 592.0))),
                tab_bar: Some(at((8.0, 606.0), (784.0, TOP_ROW_HEIGHT))),
                editor: Some(at((8.0, 648.0), (784.0, 550.0))),
                ..NOTHING
            },
        },
        Case {
            name: "narrow: the IDE covers the chat",
            group: with_tab,
            size: (640.0, 480.0),
            side: SidebarSide::Left,
            expected: Presentation {
                mode: ViewMode::Cover,
                card: Some(at((0.0, 0.0), (640.0, 480.0))),
                tab_bar: Some(at((0.0, 0.0), (640.0, TOP_ROW_HEIGHT))),
                editor: Some(at((0.0, 42.0), (640.0, 438.0))),
                ..NOTHING
            },
        },
        Case {
            name: "a spread IDE floats over the whole group, inset on every side",
            group: spread_to_cover,
            size: (1200.0, 800.0),
            side: SidebarSide::Left,
            expected: Presentation {
                mode: ViewMode::Cover,
                card: Some(at((8.0, 8.0), (1184.0, 784.0))),
                tab_bar: Some(at((8.0, 8.0), (1184.0, TOP_ROW_HEIGHT))),
                editor: Some(at((8.0, 50.0), (1184.0, 742.0))),
                ..NOTHING
            },
        },
        Case {
            name: "under 700 pixels even a spread IDE fills the group edge to edge",
            group: spread_to_cover,
            size: (600.0, 800.0),
            side: SidebarSide::Left,
            expected: Presentation {
                mode: ViewMode::Cover,
                card: Some(at((0.0, 0.0), (600.0, 800.0))),
                tab_bar: Some(at((0.0, 0.0), (600.0, TOP_ROW_HEIGHT))),
                editor: Some(at((0.0, 42.0), (600.0, 758.0))),
                ..NOTHING
            },
        },
        Case {
            name: "narrow: the selected chat covers the IDE under its own header",
            group: chat_picked,
            size: (640.0, 480.0),
            side: SidebarSide::Left,
            expected: Presentation {
                mode: ViewMode::Cover,
                chat_header: Some(at((0.0, 0.0), (640.0, TOP_ROW_HEIGHT))),
                chat: Some(at((0.0, 0.0), (640.0, 480.0))),
                ..NOTHING
            },
        },
        Case {
            name: "a closed IDE leaves the chat alone",
            group: editor_closed,
            size: (1200.0, 800.0),
            side: SidebarSide::Left,
            expected: Presentation {
                chat_header: Some(at((0.0, 0.0), (1200.0, TOP_ROW_HEIGHT))),
                chat: Some(at((0.0, 0.0), (1200.0, 800.0))),
                ..NOTHING
            },
        },
        Case {
            name: "Settings fills the whole area with no tab bar",
            group: settings,
            size: (1200.0, 800.0),
            side: SidebarSide::Left,
            expected: Presentation {
                editor: Some(at((0.0, 0.0), (1200.0, 800.0))),
                ..NOTHING
            },
        },
    ];

    type Seen = (ViewMode, (bool, bool));
    type ModeCase = (fn() -> PaneGroup, (f32, f32), Seen);

    const MODES: &[ModeCase] = &[
        (with_tab, (699.0, 900.0), (ViewMode::Cover, (false, true))),
        (
            chat_picked,
            (699.0, 900.0),
            (ViewMode::Cover, (true, false)),
        ),
        (
            with_tab,
            (700.0, 500.0),
            (ViewMode::SideBySide, (true, true)),
        ),
        (
            chat_picked,
            (700.0, 500.0),
            (ViewMode::SideBySide, (true, true)),
        ),
        (with_tab, (700.0, 900.0), (ViewMode::Stacked, (true, true))),
        (
            chat_picked,
            (700.0, 900.0),
            (ViewMode::Stacked, (true, true)),
        ),
        (
            spread_to_cover,
            (1200.0, 800.0),
            (ViewMode::Cover, (false, true)),
        ),
    ];

    #[test]
    fn a_narrow_or_spread_ide_covers_the_chat_unless_the_chat_is_selected() {
        for (group, size, expected) in MODES {
            let shown = Presentation::of(&group(), at((0.0, 0.0), *size), SidebarSide::Left);
            let seen = (shown.mode, (shown.chat.is_some(), shown.editor.is_some()));
            assert_eq!(seen, *expected, "{size:?} {:?}", group());
        }
    }

    fn halved(group: PaneGroup) -> PaneGroup {
        PaneGroup {
            chat_share: Some(0.5),
            ..group
        }
    }

    #[test]
    fn a_dragged_chat_keeps_both_sides_at_develop_s_minimum() {
        let cases = [
            ("beside", ViewMode::SideBySide, (1006.0, 800.0), 600.0, 0.6),
            ("covering", ViewMode::Cover, (1006.0, 800.0), 600.0, 0.6),
            (
                "too narrow",
                ViewMode::SideBySide,
                (1006.0, 800.0),
                100.0,
                0.34,
            ),
            (
                "too wide",
                ViewMode::SideBySide,
                (1006.0, 800.0),
                900.0,
                0.66,
            ),
            ("stacked", ViewMode::Stacked, (800.0, 1006.0), 50.0, 0.16),
            ("no room", ViewMode::SideBySide, (506.0, 800.0), 100.0, 0.5),
        ];
        for (name, mode, size, wanted, share) in cases {
            let area = at((0.0, 0.0), size);
            let got = Presentation::chat_share_for(mode, area, wanted);
            assert!((got - share).abs() < 1e-6, "{name}: {got}");
        }
    }

    #[test]
    fn a_group_lays_out_its_chat_and_editor_as_develop_does() {
        for case in CASES {
            let area = at((0.0, 0.0), case.size);
            let shown = Presentation::of(&halved((case.group)()), area, case.side);
            assert_eq!(shown, case.expected, "{}", case.name);
        }
    }
}
