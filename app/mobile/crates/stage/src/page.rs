pub(crate) mod arrangement;
pub(crate) mod columns;
pub(crate) mod cover;
pub(crate) mod place;
pub(crate) mod room;
pub(crate) mod sides;

const THREADS_LEAST: f32 = 300.0;
const THREAD_LEAST: f32 = 380.0;
const CODE_LEAST: f32 = 420.0;
const FILES_LEAST: f32 = 260.0;
const FILES_STOP: f32 = 3.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub enum Page {
    Threads,
    Thread,
    Code,
    Files,
}

impl Page {
    pub const COUNT: usize = 4;

    pub const ALL: [Self; Self::COUNT] = [Self::Threads, Self::Thread, Self::Code, Self::Files];

    pub(crate) const BOTTOM_TO_TOP: [Self; Self::COUNT] =
        [Self::Threads, Self::Thread, Self::Files, Self::Code];

    #[must_use]
    pub fn least_width(self) -> f32 {
        match self {
            Self::Threads => THREADS_LEAST,
            Self::Thread => THREAD_LEAST,
            Self::Code => CODE_LEAST,
            Self::Files => FILES_LEAST,
        }
    }

    pub(crate) fn stop(self) -> f32 {
        match self {
            Self::Threads => 0.0,
            Self::Thread => 1.0,
            Self::Code => 2.0,
            Self::Files => FILES_STOP,
        }
    }

    pub(crate) fn at(position: f32) -> Self {
        Self::ALL
            .into_iter()
            .rev()
            .find(|page| page.stop() <= position.round())
            .unwrap_or(Self::Threads)
    }

    pub(crate) fn lies_above(
        self,
        other: Self,
    ) -> bool {
        Self::BOTTOM_TO_TOP
            .into_iter()
            .skip_while(|below| *below != other)
            .skip(1)
            .any(|above| above == self)
    }

    pub(crate) fn before(self) -> Option<Self> {
        Self::ALL.into_iter().rev().find(|page| *page < self)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn pages_stand_in_their_order_with_the_least_widths_of_the_rfc() {
        type Case = (Page, f32, Option<Page>);
        const CASES: [Case; 4] = [
            (Page::Threads, 300.0, None),
            (Page::Thread, 380.0, Some(Page::Threads)),
            (Page::Code, 420.0, Some(Page::Thread)),
            (Page::Files, 260.0, Some(Page::Code)),
        ];
        assert_eq!(CASES.map(|(page, ..)| page), Page::ALL);
        for (page, least, before) in CASES {
            assert_eq!((page.least_width(), page.before()), (least, before));
        }
    }

    #[test]
    fn the_code_lies_on_top_so_that_the_files_come_out_from_under_it() {
        const CASES: [(Page, Page, bool); 6] = [
            (Page::Code, Page::Files, true),
            (Page::Files, Page::Code, false),
            (Page::Files, Page::Thread, true),
            (Page::Thread, Page::Threads, true),
            (Page::Threads, Page::Code, false),
            (Page::Code, Page::Code, false),
        ];
        for (page, other, above) in CASES {
            assert_eq!(page.lies_above(other), above, "{page:?} and {other:?}");
        }
    }

    #[test]
    fn a_position_belongs_to_the_nearest_page() {
        const CASES: [(f32, Page); 6] = [
            (-0.3, Page::Threads),
            (0.4, Page::Threads),
            (0.6, Page::Thread),
            (2.0, Page::Code),
            (2.6, Page::Files),
            (3.2, Page::Files),
        ];
        for (position, page) in CASES {
            assert_eq!(Page::at(position), page, "at {position}");
        }
    }
}
