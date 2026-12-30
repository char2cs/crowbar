use crate::page::Page;
use crate::page::columns::columns;
use crate::page::cover::cover;
use crate::page::place::Place;

const SIDE_BY_SIDE_FROM: f32 = 680.0;
const A_LITTLE: f32 = 0.001;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Arrangement {
    OnePage,
    SideBySide,
}

impl Arrangement {
    pub(crate) fn of(width: f32) -> Self {
        if width < SIDE_BY_SIDE_FROM {
            return Self::OnePage;
        }
        Self::SideBySide
    }

    pub(crate) fn first_stop(self) -> f32 {
        self.last_shown(Page::Threads).stop()
    }

    pub(crate) fn place(
        self,
        page: Page,
        (position, width): (f32, f32),
    ) -> Place {
        let (from, to) = self.gap(position);
        let share = position.clamp(from.stop(), to.stop()) - from.stop();
        let there = self.resting(page, to, width);
        self.resting(page, from, width).toward(there, share)
    }

    pub(crate) fn change(
        self,
        page: Page,
        (position, width): (f32, f32),
    ) -> Place {
        let (from, to) = self.gap(position);
        self.resting(page, to, width)
            .minus(self.resting(page, from, width))
    }

    pub(crate) fn travel(
        self,
        (position, toward): (f32, f32),
        width: f32,
    ) -> f32 {
        let ahead = toward.signum().mul_add(A_LITTLE, position);
        Page::ALL
            .into_iter()
            .map(|page| self.change(page, (ahead, width)).left.abs())
            .fold(1.0, f32::max)
    }

    fn gap(
        self,
        position: f32,
    ) -> (Page, Page) {
        let last_start = Page::Code.stop();
        let from = Page::at(position.floor().clamp(self.first_stop(), last_start));
        (from, Page::at(from.stop() + 1.0))
    }

    fn resting(
        self,
        page: Page,
        opened: Page,
        width: f32,
    ) -> Place {
        let opened = self.last_shown(opened);
        match self {
            Self::OnePage => cover(page, opened, width),
            Self::SideBySide => columns(page, opened, width),
        }
    }

    fn last_shown(
        self,
        opened: Page,
    ) -> Page {
        match self {
            Self::OnePage => opened,
            Self::SideBySide => opened.max(Page::Thread),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn below_680_there_is_one_page_and_from_there_on_they_stand_side_by_side() {
        const CASES: [(f32, Arrangement, f32); 5] = [
            (320.0, Arrangement::OnePage, 0.0),
            (402.0, Arrangement::OnePage, 0.0),
            (679.9, Arrangement::OnePage, 0.0),
            (680.0, Arrangement::SideBySide, 1.0),
            (1376.0, Arrangement::SideBySide, 1.0),
        ];
        for (width, arrangement, first) in CASES {
            assert_eq!(Arrangement::of(width), arrangement, "at {width}");
            assert_eq!(arrangement.first_stop(), first, "at {width}");
        }
    }

    #[test]
    fn a_slide_is_as_long_as_the_way_of_the_page_that_moves_the_farthest() {
        type Case = (f32, (f32, f32), f32);
        const CASES: [Case; 9] = [
            (402.0, (0.5, 1.0), 402.0),
            (402.0, (1.5, 1.0), 402.0),
            (402.0, (2.5, 1.0), 352.0),
            (402.0, (2.0, 1.0), 352.0),
            (402.0, (2.0, -1.0), 402.0),
            (834.0, (1.5, 1.0), 454.0),
            (834.0, (1.0, -1.0), 454.0),
            (1210.0, (1.5, 1.0), 470.0),
            (1210.0, (3.0, -1.0), 410.0),
        ];
        for (width, position, travel) in CASES {
            let found = Arrangement::of(width).travel(position, width);
            assert_eq!(found, travel, "at {position:?} of {width}");
        }
    }

    #[test]
    fn a_place_between_two_pages_is_on_the_way() {
        const CASES: [(Page, f32, f32); 5] = [
            (Page::Thread, 0.5, 201.0),
            (Page::Code, 1.75, 100.5),
            (Page::Code, 2.5, -176.0),
            (Page::Threads, -0.2, 0.0),
            (Page::Code, 3.4, -352.0),
        ];
        for (page, position, left) in CASES {
            let place = Arrangement::OnePage.place(page, (position, 402.0));
            assert_eq!(place.left, left, "{page:?} at {position}");
        }
    }
}
