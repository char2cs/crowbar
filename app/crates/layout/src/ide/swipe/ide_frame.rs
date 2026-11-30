use crate::ide::presentation::{Presentation, TOP_ROW_HEIGHT, covering, cut_top};
use crate::ide::swipe::kept_size::KeptSize;
use crate::ide::swipe::track::ide_stop::IdeStop;
use crate::tree::edge::Edge;
use crate::tree::geometry::rect::Rect;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct IdeFrame {
    pub card: Rect,
    pub chat: Rect,
    pub chat_shown: Rect,
    pub chat_opacity: f32,
    page: KeptSize,
    chat_size: KeptSize,
}

impl IdeFrame {
    #[must_use]
    pub fn of(
        stop: IdeStop,
        context: Edge,
        area: Rect,
        chat_share: f32,
    ) -> Self {
        let share = (area, chat_share);
        let frame = match stop {
            IdeStop::Dock(edge) => docked(edge, share),
            IdeStop::Full => full(context, share),
            IdeStop::Closed(edge) => closed(edge, share),
        };
        Self {
            page: KeptSize::of(frame.card),
            chat_size: KeptSize::of(frame.chat),
            ..frame
        }
    }

    #[must_use]
    pub fn looks_like(
        &self,
        other: &Self,
    ) -> bool {
        let seen = |frame: &Self| (frame.card, frame.chat_shown, frame.chat_opacity);
        seen(self) == seen(other)
    }

    #[must_use]
    pub fn page_card(&self) -> Rect {
        self.page.cornered_in(self.card)
    }

    #[must_use]
    pub fn chat_page(&self) -> Rect {
        self.chat_size.centred_on(self.chat)
    }

    #[must_use]
    pub fn mix(
        &self,
        to: &Self,
        k: f32,
    ) -> Self {
        let card = self.card.mix(to.card, k);
        let chat = self.chat.mix(to.chat, k).overlap(self.chat.hull(to.chat));
        let shown = self.chat_shown.mix(to.chat_shown, k).overlap(chat);
        let opacity = self.chat_opacity + (to.chat_opacity - self.chat_opacity) * k;
        Self {
            card,
            chat,
            chat_shown: shown.uncovered_by(card),
            chat_opacity: opacity.clamp(0.0, 1.0),
            page: self.page.larger(to.page),
            chat_size: self.chat_size.larger(to.chat_size),
        }
    }

    #[must_use]
    pub fn card_rows(&self) -> (Rect, Rect) {
        let (bar, _) = cut_top(self.card, TOP_ROW_HEIGHT);
        let (_, page) = cut_top(self.page_card(), TOP_ROW_HEIGHT);
        (bar, page)
    }

    pub(crate) fn nudged(
        self,
        (drawn, since): (&Self, &Self),
        weight: f32,
        area: Rect,
    ) -> Self {
        let moved = |base: Rect, drawn: Rect, since: Rect| Rect {
            x: base.x + (drawn.x - since.x) * weight,
            y: base.y + (drawn.y - since.y) * weight,
            width: base.width + (drawn.width - since.width) * weight,
            height: base.height + (drawn.height - since.height) * weight,
        };
        let card = moved(self.card, drawn.card, since.card);
        let chat = moved(self.chat, drawn.chat, since.chat).overlap(area);
        let shown = moved(self.chat_shown, drawn.chat_shown, since.chat_shown).overlap(chat);
        let opacity = self.chat_opacity + (drawn.chat_opacity - since.chat_opacity) * weight;
        Self {
            card,
            chat,
            chat_shown: shown.uncovered_by(card),
            chat_opacity: opacity.clamp(0.0, 1.0),
            page: self.page.larger(drawn.page),
            chat_size: self
                .chat_size
                .larger(drawn.chat_size)
                .larger(KeptSize::of(chat)),
        }
    }
}

fn docked(
    edge: Edge,
    (area, chat_share): (Rect, f32),
) -> IdeFrame {
    let parts = Presentation::docked(area, edge, chat_share);
    let chat = parts.chat.unwrap_or(area);
    IdeFrame {
        card: parts.card.unwrap_or(area),
        chat,
        chat_shown: chat,
        chat_opacity: 1.0,
        page: KeptSize::NONE,
        chat_size: KeptSize::NONE,
    }
}

fn full(
    context: Edge,
    (area, chat_share): (Rect, f32),
) -> IdeFrame {
    let room = IdeStop::can_dock(context, area).then(|| docked(context, (area, chat_share)));
    let chat = room.map_or(area, |room| room.chat);
    let card = covering(area);
    IdeFrame {
        card,
        chat,
        chat_shown: before(chat, card, context),
        chat_opacity: 0.0,
        page: KeptSize::NONE,
        chat_size: KeptSize::NONE,
    }
}

fn closed(
    edge: Edge,
    (area, chat_share): (Rect, f32),
) -> IdeFrame {
    let fits = IdeStop::can_dock(edge, area);
    let dock = fits.then(|| docked(edge, (area, chat_share)));
    let card = dock.map_or_else(|| covering(area), |dock| dock.card);
    IdeFrame {
        card: outside(card, edge, area),
        chat: area,
        chat_shown: area,
        chat_opacity: 1.0,
        page: KeptSize::NONE,
        chat_size: KeptSize::NONE,
    }
}

fn before(
    chat: Rect,
    card: Rect,
    edge: Edge,
) -> Rect {
    let (past_left, past_top) = (card.x + card.width, card.y + card.height);
    let side = match edge {
        Edge::Left => Rect {
            x: past_left,
            width: chat.x + chat.width - past_left,
            ..chat
        },
        Edge::Right => Rect {
            width: card.x - chat.x,
            ..chat
        },
        Edge::Top => Rect {
            y: past_top,
            height: chat.y + chat.height - past_top,
            ..chat
        },
        Edge::Bottom => Rect {
            height: card.y - chat.y,
            ..chat
        },
    };
    side.overlap(chat)
}

fn outside(
    card: Rect,
    edge: Edge,
    area: Rect,
) -> Rect {
    match edge {
        Edge::Left => Rect {
            x: area.x - card.width,
            ..card
        },
        Edge::Right => Rect {
            x: area.x + area.width,
            ..card
        },
        Edge::Top => Rect {
            y: area.y - card.height,
            ..card
        },
        Edge::Bottom => Rect {
            y: area.y + area.height,
            ..card
        },
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::ide::pane_group::PaneGroup;
    use crate::ide::presentation::sidebar_side::SidebarSide;
    use IdeStop::{Closed, Dock, Full};

    const L: Edge = Edge::Left;
    const R: Edge = Edge::Right;
    const T: Edge = Edge::Top;
    const B: Edge = Edge::Bottom;

    const AREA: Rect = at((0.0, 0.0), (1006.0, 806.0));
    const NARROW: Rect = at((0.0, 0.0), (600.0, 400.0));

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

    fn overlaps(
        a: Rect,
        b: Rect,
    ) -> bool {
        let across = (a.x + a.width).min(b.x + b.width) - a.x.max(b.x);
        let down = (a.y + a.height).min(b.y + b.height) - a.y.max(b.y);
        across > 0.01 && down > 0.01
    }

    #[test]
    fn a_docked_or_full_frame_is_what_the_pane_shows_at_rest() {
        let mut group = PaneGroup::single(protocol::PaneId::new("t").unwrap());
        group.chat = Some(protocol::PaneId::new("c").unwrap());
        group.ide_edge = Some(B);
        let shown = Presentation::of(&group, AREA, SidebarSide::Left);
        let docked = IdeFrame::of(Dock(B), B, AREA, group.chat_share());
        assert_eq!(Some(docked.card), shown.card);
        assert_eq!(Some(docked.chat), shown.chat);
        assert_eq!((docked.chat_shown, docked.chat_opacity), (docked.chat, 1.0));
        group.spread = crate::ide::pane_group::ide_spread::IdeSpread::Cover;
        group.chat_selected = false;
        let covering = Presentation::of(&group, AREA, SidebarSide::Left);
        let full = IdeFrame::of(Full, B, AREA, group.chat_share());
        assert_eq!(Some(full.card), covering.card);
        assert_eq!(
            (full.chat, full.chat_opacity),
            (docked.chat, 0.0),
            "keeps its room"
        );
        let (bar, editor) = full.card_rows();
        assert_eq!(
            (Some(bar), Some(editor)),
            (covering.tab_bar, covering.editor)
        );
    }

    #[test]
    fn closed_frames_are_just_outside_their_edge_with_the_chat_whole() {
        let cases = [AREA, NARROW].map(|area| [L, R, T, B].map(|edge| (area, edge)));
        for (area, edge) in cases.concat() {
            assert_waits_outside(area, edge);
        }
    }

    fn assert_waits_outside(
        area: Rect,
        edge: Edge,
    ) {
        let closed = IdeFrame::of(Closed(edge), edge, area, 0.5);
        let card = closed.card;
        let gap = match edge {
            Edge::Left => area.x - (card.x + card.width),
            Edge::Right => card.x - (area.x + area.width),
            Edge::Top => area.y - (card.y + card.height),
            Edge::Bottom => card.y - (area.y + area.height),
        };
        assert!(gap.abs() < 1e-3, "{edge:?} {area:?}: {card:?}");
        let fits = IdeStop::can_dock(edge, area);
        let rest = [Full, Dock(edge)][usize::from(fits)];
        let seen = IdeFrame::of(rest, edge, area, 0.5).card;
        let sizes = [card, seen].map(|rect| (rect.width, rect.height));
        assert_eq!(sizes[0], sizes[1], "{edge:?}");
        let chat = (closed.chat, closed.chat_shown, closed.chat_opacity);
        assert_eq!(chat, (area, area, 1.0), "whole");
    }

    #[test]
    fn docked_to_full_clips_the_chat_to_what_the_card_leaves() {
        for edge in [L, R, T, B] {
            let docked = IdeFrame::of(Dock(edge), edge, AREA, 0.5);
            let full = IdeFrame::of(Full, edge, AREA, 0.5);
            let half = docked.mix(&full, 0.5);
            assert_eq!(half.chat, docked.chat, "{edge:?}: the page keeps its size");
            assert!((half.chat_opacity - 0.5).abs() < 1e-6, "{edge:?}");
            assert!(!overlaps(half.chat_shown, half.card), "{edge:?} {half:?}");
            assert!(
                half.chat_shown.width < half.chat.width
                    || half.chat_shown.height < half.chat.height
            );
            assert!(
                half.chat_shown.width > 0.0 && half.chat_shown.height > 0.0,
                "{edge:?}"
            );
        }
        let unfit = IdeFrame::of(Closed(R), R, NARROW, 0.5);
        let covering = IdeFrame::of(Full, R, NARROW, 0.5);
        let half = unfit.mix(&covering, 0.5);
        assert_eq!(half.chat_shown, at((0.0, 0.0), (300.0, 400.0)), "{half:?}");
        assert_eq!(covering.chat_shown.width, 0.0, "nothing of it is left");
    }

    #[test]
    fn a_card_that_only_slides_keeps_its_size_exactly() {
        let closed = IdeFrame::of(Closed(R), R, AREA, 0.45);
        let docked = IdeFrame::of(Dock(R), R, AREA, 0.45);
        for step in 0..=40_u8 {
            let k = f32::from(step) / 37.0;
            let card = closed.mix(&docked, k).card;
            assert_eq!(
                (card.width, card.height),
                (docked.card.width, docked.card.height),
                "{k}"
            );
        }
    }

    #[test]
    fn a_moving_chat_keeps_the_larger_size_and_travels_with_its_room() {
        for edge in [L, R, T, B] {
            let closed = IdeFrame::of(Closed(edge), edge, AREA, 0.5);
            let docked = IdeFrame::of(Dock(edge), edge, AREA, 0.5);
            let ends = [closed.mix(&docked, 0.0), closed.mix(&docked, 1.0)];
            assert_eq!(ends.map(|f| f.chat), [AREA, docked.chat], "{edge:?}");
            assert_eq!(ends[0].chat_page(), AREA, "{edge:?}: no jump");
            [0.3, 0.7, 1.0]
                .map(|k| closed.mix(&docked, k))
                .into_iter()
                .for_each(|frame| assert_anchored(frame, edge));
        }
    }

    fn assert_anchored(
        frame: IdeFrame,
        edge: Edge,
    ) {
        let (page, room) = (frame.chat_page(), frame.chat);
        assert_eq!(
            KeptSize::of(page),
            KeptSize::of(AREA),
            "{edge:?}: never resized"
        );
        let across = (page.x + page.width / 2.0) - (room.x + room.width / 2.0);
        let down = page.y - room.y;
        assert!(
            across.abs() < 1e-3 && down.abs() < 1e-3,
            "{edge:?}: {page:?} {room:?}"
        );
    }

    #[test]
    fn a_spreading_card_lays_its_page_out_at_the_full_size_both_ways() {
        let docked = IdeFrame::of(Dock(R), R, AREA, 0.5);
        let full = IdeFrame::of(Full, R, AREA, 0.5);
        let wanted = KeptSize::of(full.card_rows().1);
        for moving in [docked.mix(&full, 0.2), full.mix(&docked, 0.8)] {
            assert_eq!(KeptSize::of(moving.card_rows().1), wanted, "{moving:?}");
        }
    }

    #[test]
    fn past_an_end_the_chat_stays_inside_the_pane_and_clear_of_the_card() {
        let closed = IdeFrame::of(Closed(R), R, AREA, 0.5);
        let docked = IdeFrame::of(Dock(R), R, AREA, 0.5);
        let beyond = closed.mix(&docked, -0.04);
        assert_eq!((beyond.chat, beyond.chat_shown), (AREA, AREA));
        assert!(beyond.card.x > closed.card.x, "the card still gives");
        let over = closed.mix(&docked, 1.04);
        assert!(over.chat_opacity <= 1.0 && !overlaps(over.chat_shown, over.card));
    }

    #[test]
    fn a_glide_across_the_pane_never_lays_the_chat_over_the_card() {
        let bottom = IdeFrame::of(Dock(B), B, AREA, 0.5);
        let full = IdeFrame::of(Full, B, AREA, 0.5);
        let top = IdeFrame::of(Dock(T), T, AREA, 0.5);
        let held = bottom.mix(&full, 0.5);
        assert!(
            held.mix(&top, 0.0).looks_like(&held),
            "no jump at the release"
        );
        for step in 0..=20_u8 {
            let seen = held.mix(&top, f32::from(step) / 20.0);
            assert!(!overlaps(seen.chat_shown, seen.card), "{step}: {seen:?}");
        }
    }
}
