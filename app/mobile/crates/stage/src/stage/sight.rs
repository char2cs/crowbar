use std::time::Instant;

use crate::page::Page;
use crate::page::arrangement::Arrangement;
use crate::page::cover::slid;
use crate::page::place::Place;
use crate::scene::Scene;
use crate::scene::level_place::LevelPlace;
use crate::scene::page_place::PagePlace;
use crate::stage::moment::Moment;
use crate::stage::{STRIP_WIDTH, Stage};

const SEAM: f32 = 0.01;

impl Stage {
    #[must_use]
    pub fn scene(
        &mut self,
        moment: Moment,
    ) -> Scene {
        self.fit(moment);
        self.drawn(moment.now)
    }

    #[must_use]
    pub fn share_of_the_thread(
        &self,
        moment: Moment,
    ) -> f32 {
        let first = Arrangement::of(moment.width).first_stop();
        let fitted = self.fitted(moment);
        let position = fitted.pages.position(moment.now).max(first);
        position.clamp(Page::Threads.stop(), Page::Thread.stop())
    }

    #[must_use]
    pub fn share_of(
        &self,
        page: Page,
        moment: Moment,
    ) -> f32 {
        let last = Page::Code.stop();
        let position = self.fitted(moment).pages.position(moment.now).min(last);
        let apart = (position - page.stop().min(last)).abs();
        match Arrangement::of(moment.width) {
            Arrangement::OnePage => (1.0 - apart).clamp(0.0, 1.0),
            Arrangement::SideBySide => 1.0,
        }
    }

    pub(crate) fn is_beneath_others(
        &self,
        page: Page,
        now: Instant,
    ) -> bool {
        let place = self.place(page, now);
        let (left, right) = (place.left.max(0.0), place.right.min(self.width));
        let is_on_screen = left < right;
        let covered_up_to = Page::ALL
            .into_iter()
            .filter(|other| other.lies_above(page))
            .map(|above| self.place(above, now))
            .filter(|above| above.right > left)
            .fold(left, further_covered);
        is_on_screen && covered_up_to >= right
    }

    pub(crate) fn drawn(
        &self,
        now: Instant,
    ) -> Scene {
        let push = self.strip.position(now) * STRIP_WIDTH;
        Scene {
            pages: Page::BOTTOM_TO_TOP.map(|page| self.page_place(page, push, now)),
            levels: self.levels(push, now),
            push,
        }
    }

    fn page_place(
        &self,
        page: Page,
        push: f32,
        now: Instant,
    ) -> PagePlace {
        let place = self.place(page, now);
        PagePlace {
            page,
            x: place.left + push,
            width: place.width(),
            visible: self.is_seen(place) && !self.is_beneath_others(page, now),
            shade: place.shade,
        }
    }

    fn levels(
        &self,
        push: f32,
        now: Instant,
    ) -> Vec<LevelPlace> {
        let threads = self.place(Page::Threads, now);
        let deepest = f32::from(self.deepest);
        let depth = self.path.position(now).clamp(0.0, deepest);
        (0..=self.deepest)
            .map(|level| (level, f32::from(level) - depth))
            .filter(|(_, ahead)| ahead.abs() < 1.0)
            .map(|(level, ahead)| (level, slid(ahead, threads.width())))
            .map(|(level, place)| LevelPlace {
                level,
                x: threads.left + place.left + push,
                width: place.width(),
                shade: place.shade,
            })
            .collect()
    }

    fn is_seen(
        &self,
        place: Place,
    ) -> bool {
        place.left < self.width && place.right > 0.0
    }
}

fn further_covered(
    reach: f32,
    above: Place,
) -> f32 {
    if above.left > reach + SEAM {
        return reach;
    }
    reach.max(above.right)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::gesture::Gesture;
    use crate::gesture::layer::Layer;
    use crate::page::Page::{Code, Files, Thread, Threads};
    use crate::test_support::{
        LARGE, ON_ITS_SIDE, PHONE, UPRIGHT, at_rest, each_with, from_left_to_right, later, place,
        start,
    };

    fn seen(
        opened: Page,
        width: f32,
    ) -> Vec<Page> {
        let scene = Stage::resting(opened, 0, width).scene(start(width));
        from_left_to_right(&scene)
    }

    #[test]
    fn where_one_page_shows_at_a_time_two_share_a_slide() {
        let deeper = Gesture::Deeper(Layer::Pages);
        for (width, want) in [(PHONE, [0.75, 0.25, 0.0, 0.0]), (ON_ITS_SIDE, [1.0; 4])] {
            let moment = start(width);
            let mut stage = Stage::resting(Threads, 0, width);
            stage.begin(deeper, moment);
            stage.follow(-width / 4.0, moment);
            let shares = Page::ALL.map(|page| stage.share_of(page, moment));
            let is_near = |(one, other): (&f32, &f32)| (one - other).abs() < 0.01;
            assert!(shares.iter().zip(&want).all(is_near), "{width}: {shares:?}");
        }
    }

    #[test]
    fn the_code_stays_whole_while_the_files_push_it_aside() {
        let moment = start(PHONE);
        for travelled in [0.0, -100.0, -300.0] {
            let mut stage = Stage::resting(Code, 0, PHONE);
            stage.begin(Gesture::Deeper(Layer::Pages), moment);
            stage.follow(travelled, moment);
            assert_eq!(stage.share_of(Code, moment), 1.0, "{travelled}");
            assert_eq!(stage.share_of(Thread, moment), 0.0, "{travelled}");
        }
    }

    #[test]
    fn the_examples_of_the_rfc_show_the_pages_it_names() {
        type Case<'a> = (f32, Page, &'a [Page]);
        let cases: [Case<'_>; 10] = [
            (ON_ITS_SIDE, Thread, &[Threads, Thread]),
            (ON_ITS_SIDE, Code, &[Threads, Thread, Code]),
            (ON_ITS_SIDE, Files, &[Thread, Code, Files]),
            (UPRIGHT, Thread, &[Threads, Thread]),
            (UPRIGHT, Code, &[Thread, Code]),
            (LARGE, Files, &[Threads, Thread, Code, Files]),
            (PHONE, Threads, &[Threads]),
            (PHONE, Thread, &[Thread]),
            (PHONE, Code, &[Code]),
            (PHONE, Files, &[Code, Files]),
        ];
        for (width, opened, pages) in cases {
            assert_eq!(seen(opened, width), pages, "{opened:?} at {width}");
        }
    }

    #[test]
    fn at_every_width_the_page_opened_last_is_seen_with_as_many_before_it_as_fit() {
        type Row<'a> = (Page, &'a [(u16, &'a [Page])]);
        let table: [Row<'_>; 4] = [
            (Threads, &[(320, &[Threads]), (680, &[Threads, Thread])]),
            (Thread, &[(320, &[Thread]), (680, &[Threads, Thread])]),
            (
                Code,
                &[
                    (320, &[Code]),
                    (800, &[Thread, Code]),
                    (1100, &[Threads, Thread, Code]),
                ],
            ),
            (
                Files,
                &[
                    (320, &[Code, Files]),
                    (1060, &[Thread, Code, Files]),
                    (1360, &[Threads, Thread, Code, Files]),
                ],
            ),
        ];
        let widths = (320..=1376).flat_map(|width| table.map(|row| (width, row)));
        for (width, (opened, steps)) in widths {
            let step = steps.iter().rfind(|(from, _)| *from <= width);
            let expected = step.map(|(_, pages)| pages.to_vec());
            assert_eq!(
                Some(seen(opened, width.into())),
                expected,
                "{opened:?} {width}"
            );
        }
    }

    #[test]
    fn side_by_side_they_fill_the_width_and_none_is_too_narrow() {
        let cases = each_with((680..=1376_u16).map(f32::from), Page::ALL);
        for (width, opened) in cases {
            let scene = Stage::resting(opened, 0, width).scene(start(width));
            let filled: f32 = scene.visible().map(|page| page.width).sum();
            assert!((filled - width).abs() < 0.01, "{opened:?} at {width}");
            let mut seen = scene.visible();
            let too_narrow = seen.find(|seen| seen.width < seen.page.least_width());
            assert_eq!(too_narrow, None, "{opened:?} at {width}");
            let threads = place(&scene, Threads).width;
            assert!((300.0..=360.0).contains(&threads), "{threads} at {width}");
        }
    }

    #[test]
    fn the_whole_pane_is_pushed_and_keeps_its_size() {
        for (width, page) in each_with([PHONE, UPRIGHT, ON_ITS_SIDE], Page::ALL) {
            let began = start(width);
            let mut stage = Stage::resting(Threads, 0, width);
            let before = stage.scene(began);
            stage.open_strip(began);
            let after = stage.scene(at_rest(began));
            assert_eq!(after.push, 88.0);
            assert_eq!(from_left_to_right(&after), from_left_to_right(&before));
            let (was, is) = (place(&before, page), place(&after, page));
            assert_eq!((is.x, is.width), (was.x + 88.0, was.width), "{page:?}");
        }
    }

    #[test]
    fn going_into_a_folder_and_back_is_the_same_slide() {
        let widths = [(PHONE, 402.0), (ON_ITS_SIDE, 360.0)];
        for ((width, across), milliseconds) in each_with(widths, [10, 50, 90, 150, 220, 290]) {
            let began = start(width);
            let mut inward = Stage::resting(Threads, 1, width);
            let mut outward = Stage::resting(Threads, 2, width);
            inward.open_level(2, began);
            outward.open_level(1, began);
            let moment = later(began, milliseconds);
            let [going_in, coming_out] =
                [inward, outward].map(|mut stage| stage.scene(moment).levels);
            assert_eq!((going_in.len(), coming_out.len()), (2, 2), "{milliseconds}");
            let together = |index: usize| going_in[index].x + coming_out[index].x;
            assert!((together(1) - across).abs() < 0.01, "after {milliseconds}");
            assert!(
                (together(0) + 0.3 * across).abs() < 0.01,
                "after {milliseconds}"
            );
            let shade = going_in[0].shade + coming_out[0].shade;
            assert!((shade - 0.22).abs() < 1e-4, "after {milliseconds}");
        }
    }

    #[test]
    fn a_path_at_rest_shows_one_level_over_the_whole_list() {
        let cases = [
            (PHONE, 0, 402.0),
            (PHONE, 3, 402.0),
            (ON_ITS_SIDE, 2, 360.0),
        ];
        for (width, level, across) in cases {
            let scene = Stage::resting(Threads, level, width).scene(start(width));
            let seen = scene
                .levels
                .iter()
                .map(|place| (place.level, place.x, place.width));
            assert_eq!(
                seen.collect::<Vec<_>>(),
                [(level, 0.0, across)],
                "at {width}"
            );
        }
    }

    #[test]
    fn the_thread_has_its_share_of_the_list_while_it_slides_and_all_of_it_beside_it() {
        let deeper = Gesture::Deeper(Layer::Pages);
        let mut sliding = Stage::resting(Threads, 0, PHONE);
        sliding.begin(deeper, start(PHONE));
        sliding.follow(-PHONE / 4.0, start(PHONE));
        let cases = [
            (Stage::resting(Threads, 0, PHONE), PHONE, 0.0),
            (sliding, PHONE, 0.25),
            (Stage::resting(Files, 0, PHONE), PHONE, 1.0),
            (Stage::resting(Threads, 0, UPRIGHT), UPRIGHT, 1.0),
            (Stage::resting(Threads, 0, PHONE), UPRIGHT, 1.0),
        ];
        for (stage, width, share) in cases {
            let found = stage.share_of_the_thread(start(width));
            assert!(
                (found - share).abs() < 0.01,
                "{stage:?} at {width}: {found}"
            );
        }
    }
}
