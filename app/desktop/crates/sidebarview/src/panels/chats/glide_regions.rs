use std::iter::Peekable;
use std::ops::Range;
use std::slice::Iter;

use sidebar::RowId;

use crate::panels::chats::folds::GLIDE_ROWS;
use crate::panels::chats::shown_cache::ShownRows;
use crate::sidebar::ROW_PITCH;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Region {
    pub(crate) first: usize,
    pub(crate) end: usize,
    pub(crate) share: f32,
}

impl Region {
    pub(crate) fn of(
        shown: &ShownRows,
        (row, hint, share): (&RowId, usize, f32),
    ) -> Option<Self> {
        let position = Self::position(shown, row, hint)?;
        let depth = shown.row_at(position)?.depth;
        let len = shown.shown.len();
        let limit = (position + GLIDE_ROWS + 2).min(len);
        let deeper = |at: &usize| shown.row_at(*at).is_none_or(|below| below.depth <= depth);
        let end = (position + 1..limit)
            .find(deeper)
            .or((limit == len).then_some(len))?;
        let draft = shown.draft.as_ref();
        let inside = draft.is_some_and(|draft| {
            draft.slot == end
                && shown
                    .rows()
                    .get(draft.owner)
                    .is_some_and(|owner| owner.depth >= depth)
        });
        let at_end = draft.is_some_and(|draft| draft.slot == end);
        let end = shown.line_of(end) - usize::from(at_end && !inside);
        Some(Self {
            first: shown.line_of(position),
            end,
            share,
        })
    }

    fn position(
        shown: &ShownRows,
        row: &RowId,
        hint: usize,
    ) -> Option<usize> {
        if shown.row_at(hint).is_some_and(|at| &at.id == row) {
            return Some(hint);
        }
        let index = shown.rows().iter().position(|at| &at.id == row)?;
        shown.shown.position(index)
    }

    fn reaching(
        &self,
        range: &Range<usize>,
    ) -> Option<Range<usize>> {
        let touches = self.first < range.end && self.end > range.start;
        let covered = range.start <= self.first && self.end <= range.end;
        (touches && !covered).then(|| range.start.min(self.first)..range.end.max(self.end))
    }

    fn lines(&self) -> usize {
        self.end.saturating_sub(self.first + 1)
    }

    fn natural(&self) -> f32 {
        f32::from(u16::try_from(self.lines()).unwrap_or(u16::MAX)) * ROW_PITCH
    }
}

pub(crate) fn trim(regions: &[Region]) -> f32 {
    lost(&mut regions.iter().peekable(), usize::MAX)
}

fn lost(
    regions: &mut Peekable<Iter<'_, Region>>,
    until: usize,
) -> f32 {
    let mut total = 0.0;
    while let Some(region) = regions.next_if(|region| region.first < until) {
        let inner = lost(regions, region.end);
        total += region.natural() * (1.0 - region.share) + region.share * inner;
    }
    total
}

pub(crate) fn widen(
    mut range: Range<usize>,
    regions: &[Region],
    lines: usize,
) -> Range<usize> {
    while let Some(wider) = regions.iter().find_map(|region| region.reaching(&range)) {
        range = wider;
    }
    let shifted: usize = regions.iter().map(Region::lines).sum();
    range.start..(range.end + shifted).min(lines)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn region(
        first: usize,
        end: usize,
        share: f32,
    ) -> Region {
        Region { first, end, share }
    }

    #[test]
    fn a_region_loses_the_share_it_has_not_yet_closed() {
        let regions = [region(3, 8, 0.25)];
        assert_eq!(trim(&regions), 4.0 * ROW_PITCH * 0.75);
        assert_eq!(trim(&[]), 0.0, "nothing moves");
    }

    #[test]
    fn a_region_inside_another_is_scaled_by_it_and_a_later_one_adds() {
        let regions = [region(0, 7, 0.5), region(2, 5, 0.5), region(10, 12, 0.0)];
        let inner = 2.0 * ROW_PITCH * 0.5;
        let outer = 6.0 * ROW_PITCH * 0.5 + 0.5 * inner;
        let later = ROW_PITCH;
        assert_eq!(trim(&regions), outer + later);
    }

    #[test]
    fn the_window_grows_to_hold_a_region_it_touches_and_the_rows_that_rise() {
        let regions = [region(8, 12, 0.5), region(40, 44, 0.5)];
        assert_eq!(
            widen(10..20, &regions, 100),
            8..26,
            "touching, then room for 6 lines"
        );
        assert_eq!(
            widen(20..30, &regions[..1], 100),
            20..33,
            "above the window: only room"
        );
        assert_eq!(widen(0..30, &[], 100), 0..30, "no glides, no change");
        assert_eq!(
            widen(95..100, &regions[1..], 100),
            95..100,
            "never past the rows"
        );
    }
}
