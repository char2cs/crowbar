use std::time::Instant;

use crate::page::Page;
use crate::page::arrangement::Arrangement;
use crate::page::cover::slid;
use crate::page::place::Place;
use crate::page::sides::Sides;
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
        let first = Arrangement::of(moment.room).first_stop();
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
        match Arrangement::of(moment.room) {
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
        let (left, right) = (place.left.max(0.0), place.right.min(self.room.width));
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
        let open = self.strip.position(now);
        let shift = open * STRIP_WIDTH;
        let push = open * (STRIP_WIDTH + self.room.sides.left);
        let page_place = |page| self.page_place(page, (shift, push), now);
        Scene {
            pages: Page::BOTTOM_TO_TOP.map(page_place),
            levels: self.levels(page_place(Page::Threads), now),
            push,
            shift,
        }
    }

    fn page_place(
        &self,
        page: Page,
        (shift, push): (f32, f32),
        now: Instant,
    ) -> PagePlace {
        let place = self.place(page, now);
        let x = place.left + shift;
        let most = place.sides.left.min(push - shift);
        let under_the_strip = (push - x).min(most).max(0.0);
        let left = place.sides.left - under_the_strip;
        let sides = Sides {
            left,
            ..place.sides
        };
        PagePlace {
            page,
            x: x + under_the_strip,
            width: place.width() - under_the_strip,
            sides,
            visible: self.is_seen(place) && !self.is_beneath_others(page, now),
            shade: place.shade,
        }
    }

    fn levels(
        &self,
        threads: PagePlace,
        now: Instant,
    ) -> Vec<LevelPlace> {
        let deepest = f32::from(self.deepest);
        let depth = self.path.position(now).clamp(0.0, deepest);
        (0..=self.deepest)
            .map(|level| (level, f32::from(level) - depth))
            .filter(|(_, ahead)| ahead.abs() < 1.0)
            .map(|(level, ahead)| (level, slid(ahead, threads.width)))
            .map(|(level, place)| LevelPlace {
                level,
                x: threads.x + place.left,
                width: place.width(),
                shade: place.shade,
            })
            .collect()
    }

    fn is_seen(
        &self,
        place: Place,
    ) -> bool {
        place.left < self.room.width && place.right > 0.0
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
    use crate::page::room::Room;
    use crate::test_support::{
        DUO, LARGE, ON_ITS_SIDE, PHONE, SIDEWAYS, UPRIGHT, at_rest, each_with, from_left_to_right,
        later, place, start,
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

    const NARROW: Room = Room {
        width: 700.0,
        ..SIDEWAYS
    };

    type Read = (Page, (f32, f32), (f32, f32));

    fn read(scene: &Scene) -> Vec<Read> {
        let places = scene.visible().map(|place| {
            let (from, to) = (place.x, place.x + place.width);
            let read = (from + place.sides.left, to - place.sides.right);
            (place.page, (from, to), read)
        });
        places.collect()
    }

    type Ground<'a> = (Room, Page, &'a [Read]);
    const GROUNDS: [Ground<'_>; 7] = [
        (DUO, Threads, &[(Threads, (0.0, 466.0), (0.0, 382.0))]),
        (DUO, Thread, &[(Thread, (0.0, 466.0), (0.0, 382.0))]),
        (
            DUO,
            Files,
            &[
                (Files, (50.0, 466.0), (50.0, 382.0)),
                (Code, (-416.0, 50.0), (-416.0, -34.0)),
            ],
        ),
        (
            SIDEWAYS,
            Thread,
            &[
                (Threads, (0.0, 419.0), (59.0, 419.0)),
                (Thread, (419.0, 874.0), (419.0, 815.0)),
            ],
        ),
        (SIDEWAYS, Code, &[(Code, (0.0, 874.0), (59.0, 815.0))]),
        (
            SIDEWAYS,
            Files,
            &[
                (Files, (479.0, 874.0), (479.0, 815.0)),
                (Code, (0.0, 479.0), (59.0, 479.0)),
            ],
        ),
        (
            NARROW,
            Files,
            &[
                (Files, (109.0, 700.0), (109.0, 641.0)),
                (Code, (-591.0, 109.0), (-532.0, 50.0)),
            ],
        ),
    ];

    #[test]
    fn the_ground_reaches_the_edges_and_what_is_read_stays_between_the_sides() {
        for (room, opened, want) in GROUNDS {
            let scene = Stage::resting(opened, 0, room).scene(start(room));
            assert_eq!(read(&scene), want, "{opened:?} in {room:?}");
        }
    }

    #[test]
    fn a_page_that_slides_between_the_sides_leaves_no_gap_and_ends_at_the_edges() {
        for (from, to) in each_with([Thread, Code, Files], [Thread, Code, Files]) {
            let began = start(SIDEWAYS);
            let mut stage = Stage::resting(from, 0, SIDEWAYS);
            stage.open(to, began);
            let mut places = read(&stage.scene(later(began, 90)));
            places.sort_by(|(_, one, _), (_, other, _)| one.0.total_cmp(&other.0));
            let is_whole = places
                .windows(2)
                .all(|two| (two[0].1.1 - two[1].1.0).abs() < 0.05);
            let ends = places.first().zip(places.last());
            let reaches = ends.is_some_and(|(first, last)| first.1.0 <= 0.0 && last.1.1 >= 874.0);
            assert!(is_whole && reaches, "{from:?} {to:?}: {places:?}");
        }
    }

    #[test]
    fn the_hosts_open_beside_the_left_side_and_nothing_read_changes_its_width() {
        let began = start(SIDEWAYS);
        let mut stage = Stage::resting(Thread, 0, SIDEWAYS);
        let shut = read(&stage.scene(began));
        stage.open_strip(began);
        for moment in [later(began, 60), at_rest(began)] {
            let scene = stage.scene(moment);
            let first = place(&scene, Threads);
            assert!((first.x - scene.push).abs() < 0.01, "beside the hosts");
            let open = read(&scene);
            let pairs = shut
                .iter()
                .zip(&open)
                .map(|((.., was), (.., is))| (was, is));
            let ends = pairs.flat_map(|(was, is)| [is.0 - was.0, is.1 - was.1]);
            let mut apart = ends.map(|by| (by - scene.shift).abs());
            assert!(apart.all(|apart| apart < 0.01), "{shut:?} {open:?}");
            let levels = scene.levels.first().map(|level| (level.x, level.width));
            assert_eq!(levels, Some((first.x, first.width)));
        }
        let scene = stage.scene(at_rest(began));
        assert_eq!((scene.push, scene.shift), (147.0, 88.0));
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
