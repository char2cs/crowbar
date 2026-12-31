use crate::page::Page;
use crate::page::arrangement::Arrangement;
use crate::stage::Stage;
use crate::stage::moment::Moment;

impl Stage {
    #[must_use]
    pub fn shows_one_page(&self) -> bool {
        Arrangement::of(self.width) == Arrangement::OnePage
    }

    #[must_use]
    pub fn shows_back(
        &self,
        page: Page,
    ) -> bool {
        let last = Arrangement::of(self.width).last_with_a_way_back(self.opened(), self.width);
        page != Page::Threads && page <= last
    }

    pub fn go_back(
        &mut self,
        moment: Moment,
    ) {
        if let Some(before) = self.opened().before() {
            self.open(before, moment);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::page::Page::{Code, Files, Thread, Threads};
    use crate::test_support::{LARGE, ON_ITS_SIDE, PHONE, UPRIGHT, start};

    #[test]
    fn the_way_back_is_on_the_first_page_once_the_list_has_left() {
        type Case<'a> = (f32, Page, &'a [Page]);
        let cases: [Case<'_>; 9] = [
            (PHONE, Threads, &[Thread, Code, Files]),
            (PHONE, Thread, &[Thread, Code, Files]),
            (PHONE, Files, &[Thread, Code, Files]),
            (UPRIGHT, Thread, &[]),
            (UPRIGHT, Code, &[Thread]),
            (ON_ITS_SIDE, Code, &[]),
            (ON_ITS_SIDE, Files, &[Thread]),
            (LARGE, Files, &[]),
            (680.0, Code, &[Thread, Code]),
        ];
        for (width, opened, want) in cases {
            let stage = Stage::resting(opened, 0, width);
            let shown = Page::ALL.into_iter().filter(|page| stage.shows_back(*page));
            assert_eq!(shown.collect::<Vec<_>>(), want, "{opened:?} at {width}");
        }
    }

    #[test]
    fn back_closes_the_page_opened_last() {
        let steps = [
            (Files, Code),
            (Code, Thread),
            (Thread, Threads),
            (Threads, Threads),
        ];
        for (opened, want) in steps {
            let mut stage = Stage::resting(opened, 0, PHONE);
            stage.go_back(start(PHONE));
            assert_eq!(stage.opened(), want, "{opened:?}");
        }
    }
}
