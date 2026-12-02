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
    let Some(region) = regions.next_if(|region| region.first < until) else {
        return 0.0;
    };
    let inner = lost(regions, region.end);
    let here = region.natural() * (1.0 - region.share) + region.share * inner;
    here + lost(regions, until)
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
    fn trimming_counts_what_each_region_has_not_yet_closed() {
        let cases = [
            (vec![region(3, 8, 0.25)], 4.0 * ROW_PITCH * 0.75),
            (vec![], 0.0),
            (
                vec![region(0, 7, 0.5), region(2, 5, 0.5), region(10, 12, 0.0)],
                6.0 * ROW_PITCH * 0.5 + 0.5 * (2.0 * ROW_PITCH * 0.5) + ROW_PITCH,
            ),
        ];
        for (regions, lost) in cases {
            assert_eq!(trim(&regions), lost, "{regions:?}");
        }
    }

    #[test]
    fn the_window_grows_to_hold_a_region_it_touches_and_the_rows_that_rise() {
        let regions = [region(8, 12, 0.5), region(40, 44, 0.5)];
        let cases = [
            (10..20, &regions[..], 8..26),
            (20..30, &regions[..1], 20..33),
            (0..30, &regions[..0], 0..30),
            (95..100, &regions[1..], 95..100),
        ];
        for (window, among, grown) in cases {
            assert_eq!(widen(window.clone(), among, 100), grown, "{window:?}");
        }
    }

    #[test]
    fn a_region_reaches_a_window_it_overlaps_without_covering() {
        let glide = region(8, 12, 0.5);
        let cases = [
            (10..20, Some(8..20)),
            (0..10, Some(0..12)),
            (8..12, None),
            (0..30, None),
            (20..30, None),
            (0..8, None),
        ];
        for (window, reached) in cases {
            assert_eq!(glide.reaching(&window), reached, "{window:?}");
        }
        assert_eq!(glide.lines(), 3);
        assert_eq!(glide.natural(), 3.0 * ROW_PITCH);
    }
}
