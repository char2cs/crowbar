use std::time::Instant;

use layout::TabId;
use ui::Motion;

use crate::gesture::Settle;
use crate::strip_facts::span::Span;
use crate::strip_facts::strip_metrics::{
    BODY_INSET, FLARE_BLEED, as_float, body_width, slot_width,
};
use crate::tab_bar::{TabBar, position};

type Aloft = (Option<TabId>, Span);

impl TabBar {
    pub(crate) fn uncovered(
        &self,
        tab: TabId,
        slot: Span,
        at: (Instant, Motion),
    ) -> Span {
        let whole = Span {
            x: -FLARE_BLEED,
            width: slot.width + 2.0 * FLARE_BLEED,
        };
        let above = self.aloft(at).filter(|(flying, _)| *flying != Some(tab));
        let Some((_, cover)) = above else {
            return whole;
        };
        let cover = Span {
            x: cover.x - slot.x,
            ..cover
        };
        clear_of(whole, cover, slot.width / 2.0)
    }

    fn aloft(
        &self,
        at: (Instant, Motion),
    ) -> Option<Aloft> {
        self.dragged_aloft()
            .or_else(|| self.gap_aloft())
            .or_else(|| self.settling_aloft(at))
    }

    fn dragged_aloft(&self) -> Option<Aloft> {
        let drag = self.drag.as_ref().filter(|drag| !drag.out)?;
        let body = Span {
            x: self.held_x(drag) + BODY_INSET,
            width: body_width(slot_width(self.tabs.len(), self.strip_width())),
        };
        Some((drag.engine.tab(), body))
    }

    fn gap_aloft(&self) -> Option<Aloft> {
        let (dx, _) = self.held_offset()?;
        let gap = self.gap.as_ref()?;
        let width = body_width(gap.width());
        let x = self.content_x(gap.pointer) - gap.width() / 2.0 + dx + BODY_INSET;
        Some((None, Span { x, width }))
    }

    fn settling_aloft(
        &self,
        (now, motion): (Instant, Motion),
    ) -> Option<Aloft> {
        let running = |settle: &&Settle| settle.is_running(now, motion);
        let settle = self.settle.as_ref().filter(running)?;
        let index = position(&self.tabs, settle.tab)?;
        let slot = slot_width(self.tabs.len(), self.strip_width());
        let body = Span {
            x: as_float(index) * slot + settle.offset(now, motion) + BODY_INSET,
            width: body_width(slot),
        };
        Some((Some(settle.tab), body))
    }
}

fn clear_of(
    whole: Span,
    cover: Span,
    middle: f32,
) -> Span {
    if cover.end() <= whole.x || cover.x >= whole.end() {
        return whole;
    }
    let before = Span {
        x: whole.x,
        width: (cover.x - whole.x).max(0.0),
    };
    let after = Span {
        x: cover.end(),
        width: (whole.end() - cover.end()).max(0.0),
    };
    if cover.x + cover.width / 2.0 >= middle {
        return before;
    }
    after
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_slot_keeps_the_side_the_tab_above_it_leaves_clear() {
        let whole = Span {
            x: -12.0,
            width: 264.0,
        };
        let cases = [
            ("clear of it", 300.0, (-12.0, 264.0)),
            ("over its right", 150.0, (-12.0, 162.0)),
            ("over its left", -200.0, (34.0, 218.0)),
            ("right on it", 3.0, (-12.0, 15.0)),
        ];
        for (case, x, (from, width)) in cases {
            let cover = Span { x, width: 234.0 };
            let seen = clear_of(whole, cover, 120.0);
            assert_eq!(seen, Span { x: from, width }, "{case}");
        }
    }
}
