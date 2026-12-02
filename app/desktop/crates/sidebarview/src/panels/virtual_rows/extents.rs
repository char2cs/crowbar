use std::ops::Range;
use std::rc::Rc;

pub(super) const OVERSCAN: usize = 2;
const DROP_REACH: f32 = 76.0;
const WORD: f32 = 65_536.0;

#[derive(Debug, Clone)]
pub(crate) enum Extents {
    Uniform { pitch: f32, count: usize },
    Stacked(Rc<[f32]>),
    Trimmed { by: f32, inner: Box<Extents> },
}

impl Extents {
    pub(crate) fn count(&self) -> usize {
        match self {
            Self::Uniform { count, .. } => *count,
            Self::Stacked(tops) => tops.len().saturating_sub(1),
            Self::Trimmed { inner, .. } => inner.count(),
        }
    }

    pub(crate) fn height(&self) -> f32 {
        match self {
            Self::Uniform { .. } | Self::Stacked(_) => self.top_of(self.count()),
            Self::Trimmed { by, inner } => (inner.height() - by).max(0.0),
        }
    }

    pub(crate) fn top_of(
        &self,
        index: usize,
    ) -> f32 {
        match self {
            Self::Uniform { pitch, count } => at_pitch(index.min(*count), *pitch),
            Self::Stacked(tops) => tops.get(index).or(tops.last()).copied().unwrap_or(0.0),
            Self::Trimmed { inner, .. } => inner.top_of(index),
        }
    }

    pub(crate) fn range(
        &self,
        top: f32,
        bottom: f32,
    ) -> Range<usize> {
        let lines = self.count();
        let first = self
            .tops_where(|at| at <= top - DROP_REACH)
            .saturating_sub(1);
        let end = self.tops_where(|at| at < bottom);
        let first = first.saturating_sub(OVERSCAN).min(lines);
        first..(end + OVERSCAN).clamp(first, lines)
    }

    pub(crate) fn row_at(
        &self,
        offset: f32,
    ) -> usize {
        let last = self.count().saturating_sub(1);
        self.tops_where(|at| at <= offset)
            .saturating_sub(1)
            .min(last)
    }

    pub(crate) fn trimmed(
        self,
        by: f32,
    ) -> Self {
        match self {
            Self::Trimmed { by: held, inner } => Self::Trimmed {
                by: held + by,
                inner,
            },
            other => Self::Trimmed {
                by,
                inner: Box::new(other),
            },
        }
    }

    fn tops_where(
        &self,
        holds: impl Fn(f32) -> bool,
    ) -> usize {
        first_failing(self.count() + 1, |at| holds(self.top_of(at)))
    }
}

fn first_failing(
    len: usize,
    holds: impl Fn(usize) -> bool,
) -> usize {
    narrowed(0, len, &holds)
}

fn narrowed(
    low: usize,
    high: usize,
    holds: &impl Fn(usize) -> bool,
) -> usize {
    if low >= high {
        return low;
    }
    let mid = low + (high - low) / 2;
    if holds(mid) {
        return narrowed(mid + 1, high, holds);
    }
    narrowed(low, mid, holds)
}

fn at_pitch(
    index: usize,
    pitch: f32,
) -> f32 {
    let word = |part: usize| f32::from(u16::try_from(part).unwrap_or(u16::MAX));
    let high = word(index >> u16::BITS);
    let low = word(index & usize::from(u16::MAX));
    (high * WORD + low) * pitch
}

#[cfg(test)]
mod tests {
    use super::*;

    const MANY: u16 = 500;
    const PITCH: f32 = 40.0;

    type Case = (f32, f32, Range<usize>);

    fn stacked() -> Extents {
        let tops = (0..=MANY).map(|line| f32::from(line) * PITCH);
        Extents::Stacked(tops.collect())
    }

    fn uniform() -> Extents {
        Extents::Uniform {
            pitch: PITCH,
            count: usize::from(MANY),
        }
    }

    fn in_ranges(
        extents: &Extents,
        cases: &[Case],
    ) {
        for (top, bottom, wanted) in cases {
            let shown = extents.range(*top, *bottom);
            assert_eq!(&shown, wanted, "{top}..{bottom} of {extents:?}");
        }
    }

    #[test]
    fn only_the_lines_on_screen_are_in_range() {
        const CASES: &[Case] = &[
            (0.0, 400.0, 0..12),
            (4000.0, 4400.0, 96..112),
            (19_600.0, 20_000.0, 486..500),
            (-900.0, -500.0, 0..2),
            (30_000.0, 30_400.0, 498..500),
        ];
        in_ranges(&stacked(), CASES);
        in_ranges(&uniform(), CASES);
        let nothing = Extents::Stacked(Rc::from([0.0]));
        assert_eq!(nothing.range(0.0, 400.0), 0..0, "nothing listed");
        let none = Extents::Uniform {
            pitch: PITCH,
            count: 0,
        };
        assert_eq!(none.range(0.0, 400.0), 0..0, "no rows");
    }

    #[test]
    fn uniform_and_stacked_agree_everywhere() {
        let (uniform, stacked) = (uniform(), stacked());
        for step in 0..560_u16 {
            let top = f32::from(step) * 37.0 - 200.0;
            let bottom = top + 400.0;
            assert_eq!(
                uniform.range(top, bottom),
                stacked.range(top, bottom),
                "{top}"
            );
        }
        for index in [0, 1, 250, 499, 500, 501, 10_000] {
            assert_eq!(uniform.top_of(index), stacked.top_of(index), "{index}");
        }
        assert_eq!(uniform.height(), stacked.height());
        assert_eq!(uniform.count(), stacked.count());
    }

    #[test]
    fn a_million_rows_are_found_without_listing_them() {
        let extents = Extents::Uniform {
            pitch: PITCH,
            count: 1_000_000,
        };
        assert_eq!(extents.height(), 40_000_000.0);
        assert_eq!(extents.top_of(500_000), 20_000_000.0);
        let shown = extents.range(20_000_000.0, 20_000_400.0);
        assert!(shown.contains(&500_000) && shown.len() <= 16, "{shown:?}");
    }

    #[test]
    fn a_trimmed_extent_is_shorter_but_leaves_every_row_where_it_was() {
        let trimmed = uniform().trimmed(100.0).trimmed(20.0);
        assert_eq!(trimmed.height(), 20_000.0 - 120.0);
        assert_eq!(trimmed.top_of(10), 400.0);
        assert_eq!(trimmed.range(0.0, 400.0), 0..12);
        assert_eq!(uniform().trimmed(1.0e9).height(), 0.0, "never negative");
    }
}
