use std::time::Instant;

use crate::gesture::Gesture;
use crate::gesture::layer::Layer;
use crate::gesture::list::List;
use crate::gesture::search::Search;
use crate::gesture::swipe::Swipe;
use crate::gesture::touch::Touch;
use crate::gesture::touch::way::Way;
use crate::page::Page;
use crate::page::arrangement::Arrangement;
use crate::slide::Slide;
use crate::stage::Stage;
use crate::stage::moment::Moment;

const ON_ITS_WAY: f32 = 0.1;
const FIRST_SPACE: usize = 0;

impl Stage {
    #[must_use]
    pub fn gesture(
        &self,
        touch: Touch,
        list: List,
        moment: Moment,
    ) -> Option<Gesture> {
        let way = touch.way()?;
        let scene = self.fitted(moment).drawn(moment.now);
        let is_on_the_strip = touch.x < scene.push;
        let page = scene.page_at(touch.x);
        let is_on_the_list = page == Some(Page::Threads);
        let swipe = Swipe { touch, way, list };
        match way {
            Way::Down if self.shows_strip() => None,
            Way::Down | Way::Up if is_on_the_list => search(swipe),
            Way::Down | Way::Up => None,
            Way::Left | Way::Right if is_on_the_strip => Some(Gesture::Strip),
            Way::Left | Way::Right => self.sideways(swipe, page?, moment),
        }
    }

    fn sideways(
        &self,
        swipe: Swipe,
        page: Page,
        moment: Moment,
    ) -> Option<Gesture> {
        let caught = self.caught(swipe, page, moment);
        if caught.is_some() || swipe.touch.scrolls_first(swipe.way) {
            return caught;
        }
        if page == Page::Threads {
            return self.on_the_list(swipe);
        }
        if swipe.way == Way::Left && self.shows_strip() {
            return Some(Gesture::Strip);
        }
        let position = self.pages.position(moment.now).round();
        let leads_somewhere = match swipe.way {
            Way::Right => position > Arrangement::of(moment.room).first_stop(),
            _ => position < Page::Files.stop(),
        };
        leads_somewhere.then(|| along(Layer::Pages, swipe.way))
    }

    fn caught(
        &self,
        swipe: Swipe,
        page: Page,
        moment: Moment,
    ) -> Option<Gesture> {
        let is_on_the_list = page == Page::Threads;
        let is_one_page = Arrangement::of(moment.room) == Arrangement::OnePage;
        let moves_with_the_pages = is_one_page || !is_on_the_list;
        if moves_with_the_pages && is_on_its_way(&self.pages, moment.now) {
            return Some(along(Layer::Pages, swipe.way));
        }
        if !is_on_the_list || swipe.list.search == Search::Open {
            return None;
        }
        if is_on_its_way(&self.strip, moment.now) {
            return Some(Gesture::Strip);
        }
        is_on_its_way(&self.path, moment.now).then(|| along(Layer::Path, swipe.way))
    }

    fn on_the_list(
        &self,
        swipe: Swipe,
    ) -> Option<Gesture> {
        let Swipe { touch, way, list } = swipe;
        if list.search == Search::Open {
            return None;
        }
        if self.shows_strip() {
            return Some(Gesture::Strip);
        }
        if self.level() > 0 {
            return (way == Way::Right).then_some(Gesture::Back(Layer::Path));
        }
        let is_at_the_start = list.space == FIRST_SPACE || touch.is_at_the_edge();
        match way {
            Way::Right if is_at_the_start => Some(Gesture::Strip),
            _ => Some(Gesture::NextSpace),
        }
    }
}

fn along(
    layer: Layer,
    way: Way,
) -> Gesture {
    match way {
        Way::Right => Gesture::Back(layer),
        _ => Gesture::Deeper(layer),
    }
}

fn is_on_its_way(
    slide: &Slide,
    now: Instant,
) -> bool {
    let position = slide.position(now);
    (position - position.round()).abs() > ON_ITS_WAY
}

fn search(swipe: Swipe) -> Option<Gesture> {
    let Swipe { touch, way, list } = swipe;
    let opens = way == Way::Down && list.search == Search::Shut;
    let shuts = way == Way::Up && list.search == Search::Open;
    let is_wanted = (opens || shuts) && !touch.scrolls_first(way);
    is_wanted.then_some(Gesture::Search)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::gesture::touch::reach::Reach;
    use crate::page::Page::{Code, Files, Thread, Threads};
    use crate::test_support::{
        DUO, ON_ITS_SIDE, PHONE, SIDEWAYS, UPRIGHT, at_rest, each_with, later, start,
    };

    const LEFT: (f32, f32) = (-9.0, 1.0);
    const RIGHT: (f32, f32) = (9.0, 1.0);
    const UP: (f32, f32) = (1.0, -9.0);
    const DOWN: (f32, f32) = (1.0, 9.0);
    const BACK: Option<Gesture> = Some(Gesture::Back(Layer::Pages));
    const DEEPER: Option<Gesture> = Some(Gesture::Deeper(Layer::Pages));
    const OUT: Option<Gesture> = Some(Gesture::Back(Layer::Path));
    const STRIP: Option<Gesture> = Some(Gesture::Strip);
    const SPACE: Option<Gesture> = Some(Gesture::NextSpace);
    const SEARCH: Option<Gesture> = Some(Gesture::Search);
    const SECOND_SPACE: List = List {
        space: 1,
        search: Search::Shut,
    };
    const SEARCHING: List = List {
        space: 0,
        search: Search::Open,
    };
    const SCROLLABLE: Reach = Reach {
        before: 80.0,
        after: 80.0,
    };

    fn at(
        x: f32,
        movement: (f32, f32),
    ) -> Touch {
        let still = Touch::default();
        Touch {
            x,
            movement,
            ..still
        }
    }

    fn scrolling(
        touch: Touch,
        reach: Reach,
    ) -> Touch {
        Touch {
            across: reach,
            along: reach,
            ..touch
        }
    }

    #[test]
    fn the_table_of_gestures_on_an_iphone() {
        let first = List::default();
        let cases = [
            ((Thread, 0), at(200.0, LEFT), first, DEEPER),
            ((Code, 0), at(200.0, LEFT), first, DEEPER),
            ((Files, 0), at(200.0, LEFT), first, None),
            ((Threads, 1), at(200.0, RIGHT), first, OUT),
            ((Threads, 1), at(10.0, RIGHT), SECOND_SPACE, OUT),
            ((Threads, 1), at(200.0, LEFT), first, None),
            ((Thread, 0), at(200.0, RIGHT), first, BACK),
            ((Code, 0), at(200.0, RIGHT), first, BACK),
            ((Files, 0), at(200.0, RIGHT), first, BACK),
            ((Files, 0), at(20.0, RIGHT), first, BACK),
            ((Threads, 0), at(200.0, RIGHT), first, STRIP),
            ((Threads, 0), at(200.0, RIGHT), SECOND_SPACE, SPACE),
            ((Threads, 0), at(29.0, RIGHT), SECOND_SPACE, STRIP),
            ((Threads, 0), at(200.0, LEFT), first, SPACE),
            ((Threads, 0), at(10.0, LEFT), first, SPACE),
            ((Threads, 0), at(200.0, DOWN), first, SEARCH),
            ((Threads, 2), at(200.0, DOWN), first, SEARCH),
            ((Threads, 0), at(200.0, UP), first, None),
            ((Threads, 0), at(200.0, DOWN), SEARCHING, None),
            ((Threads, 0), at(200.0, UP), SEARCHING, SEARCH),
            ((Threads, 0), at(200.0, RIGHT), SEARCHING, None),
            ((Thread, 0), at(200.0, DOWN), first, None),
            ((Threads, 0), at(200.0, (9.0, 8.5)), first, None),
        ];
        for ((opened, level), touch, list, expected) in cases {
            let stage = Stage::resting(opened, level, PHONE);
            let found = stage.gesture(touch, list, start(PHONE));
            assert_eq!(found, expected, "{opened:?} {level} {touch:?} {list:?}");
        }
    }

    #[test]
    fn what_can_still_scroll_goes_first_except_at_the_left_edge() {
        let at_its_top = Reach {
            before: 0.0,
            after: 80.0,
        };
        let cases = [
            (Code, at(200.0, RIGHT), SCROLLABLE, None),
            (Code, at(200.0, LEFT), SCROLLABLE, None),
            (Code, at(29.0, RIGHT), SCROLLABLE, BACK),
            (Code, at(200.0, RIGHT), at_its_top, BACK),
            (Code, at(200.0, LEFT), at_its_top, None),
            (Threads, at(200.0, DOWN), SCROLLABLE, None),
            (Threads, at(200.0, DOWN), at_its_top, SEARCH),
        ];
        for (opened, touch, reach, expected) in cases {
            let touch = scrolling(touch, reach);
            let stage = Stage::resting(opened, 0, PHONE);
            let found = stage.gesture(touch, List::default(), start(PHONE));
            assert_eq!(found, expected, "{opened:?} {touch:?}");
        }
    }

    #[test]
    fn a_finger_starts_at_the_edge_of_the_screen_whatever_its_sides_are() {
        let cases = [
            (DUO, at(29.0, RIGHT), BACK),
            (DUO, at(440.0, RIGHT), None),
            (SIDEWAYS, at(29.0, RIGHT), BACK),
            (SIDEWAYS, at(70.0, RIGHT), None),
        ];
        for (room, touch, expected) in cases {
            let touch = scrolling(touch, SCROLLABLE);
            let stage = Stage::resting(Code, 0, room);
            let found = stage.gesture(touch, List::default(), start(room));
            assert_eq!(found, expected, "{room:?} {touch:?}");
        }
    }

    #[test]
    fn side_by_side_the_page_under_the_finger_counts() {
        let cases = [
            (UPRIGHT, Thread, at(200.0, RIGHT), STRIP),
            (UPRIGHT, Thread, at(200.0, LEFT), SPACE),
            (UPRIGHT, Thread, at(200.0, DOWN), SEARCH),
            (UPRIGHT, Thread, at(600.0, DOWN), None),
            (UPRIGHT, Thread, at(600.0, RIGHT), None),
            (UPRIGHT, Thread, at(600.0, LEFT), DEEPER),
            (UPRIGHT, Code, at(10.0, RIGHT), BACK),
            (UPRIGHT, Code, at(600.0, LEFT), DEEPER),
            (ON_ITS_SIDE, Code, at(200.0, RIGHT), STRIP),
            (ON_ITS_SIDE, Code, at(500.0, RIGHT), BACK),
            (ON_ITS_SIDE, Files, at(1000.0, LEFT), None),
        ];
        for (width, opened, touch, expected) in cases {
            let stage = Stage::resting(opened, 0, width);
            let found = stage.gesture(touch, List::default(), start(width));
            assert_eq!(found, expected, "{opened:?} at {width}: {touch:?}");
        }
    }

    #[test]
    fn an_open_strip_is_moved_by_every_sideways_swipe_on_the_list() {
        let began = start(PHONE);
        let mut stage = Stage::resting(Threads, 0, PHONE);
        stage.open_strip(began);
        let cases = [(40.0, LEFT), (40.0, RIGHT), (300.0, LEFT), (300.0, RIGHT)];
        for (x, movement) in cases {
            let found = stage.gesture(at(x, movement), SECOND_SPACE, at_rest(began));
            assert_eq!(found, STRIP, "{movement:?} at {x}");
        }
    }

    #[test]
    fn a_pull_beside_an_open_strip_opens_no_search_and_an_open_one_can_still_be_shut() {
        let first = List::default();
        let cases = [
            (200.0, DOWN, first, None),
            (40.0, DOWN, first, None),
            (200.0, UP, SEARCHING, SEARCH),
        ];
        for (room, (x, movement, list, expected)) in each_with([PHONE, UPRIGHT], cases) {
            let began = start(room);
            let mut stage = Stage::resting(Threads, 0, room);
            stage.open_strip(began);
            let found = stage.gesture(at(x, movement), list, at_rest(began));
            assert_eq!(found, expected, "{movement:?} at {x} in {room:?}");
        }
    }

    #[test]
    fn an_open_strip_is_shut_first_from_every_page_beside_it() {
        let scrolled = Reach::default();
        let cases = [
            (UPRIGHT, Thread, LEFT, scrolled, STRIP),
            (UPRIGHT, Code, LEFT, scrolled, STRIP),
            (ON_ITS_SIDE, Files, LEFT, scrolled, STRIP),
            (UPRIGHT, Code, LEFT, SCROLLABLE, None),
            (UPRIGHT, Code, RIGHT, scrolled, BACK),
        ];
        for (width, opened, movement, reach, expected) in cases {
            let mut stage = Stage::resting(opened, 0, width);
            stage.open_strip(start(width));
            let touch = scrolling(at(800.0, movement), reach);
            let found = stage.gesture(touch, List::default(), at_rest(start(width)));
            assert_eq!(found, expected, "{opened:?} at {width}: {movement:?}");
        }
    }

    #[test]
    fn an_open_search_leaves_the_strip_and_the_folders_alone() {
        let began = start(PHONE);
        let resting = Stage::resting(Threads, 1, PHONE);
        let (mut strip, mut folder) = (resting, resting);
        strip.open_strip(began);
        folder.open_level(2, began);
        let list = List {
            search: Search::Open,
            ..List::default()
        };
        for (stage, movement) in each_with([strip, folder], [LEFT, RIGHT]) {
            let found = stage.gesture(at(380.0, movement), list, later(began, 70));
            assert_eq!(found, None, "{movement:?} {stage:?}");
        }
    }

    #[test]
    fn an_open_search_is_shut_only_from_its_end() {
        let list = List {
            search: Search::Open,
            ..List::default()
        };
        let cases = [(SCROLLABLE, None), (Reach::default(), SEARCH)];
        for (reach, expected) in cases {
            let stage = Stage::resting(Threads, 0, PHONE);
            let touch = scrolling(at(200.0, UP), reach);
            assert_eq!(stage.gesture(touch, list, start(PHONE)), expected);
        }
    }

    #[test]
    fn whatever_is_on_its_way_can_be_caught() {
        let began = start(PHONE);
        let resting = Stage::resting(Threads, 1, PHONE);
        let (mut page, mut folder, mut strip) = (resting, resting, resting);
        page.open(Thread, began);
        folder.open_level(2, began);
        strip.open_level(0, began);
        strip.open_strip(at_rest(began));
        let (mut closing, mut shutting) = (resting, strip);
        closing.open_level(0, began);
        shutting.shut_strip(later(began, 10_000));
        let inward = Some(Gesture::Deeper(Layer::Path));
        let cases = [
            (page, 70, LEFT, DEEPER),
            (page, 70, RIGHT, BACK),
            (folder, 70, LEFT, inward),
            (folder, 70, RIGHT, OUT),
            (strip, 5050, LEFT, STRIP),
            (closing, 70, LEFT, inward),
            (closing, 70, RIGHT, OUT),
            (shutting, 10_050, LEFT, STRIP),
        ];
        let reaches = [SCROLLABLE, Reach::default()];
        for ((stage, milliseconds, movement, expected), reach) in each_with(cases, reaches) {
            let touch = scrolling(at(380.0, movement), reach);
            let found = stage.gesture(touch, List::default(), later(began, milliseconds));
            assert_eq!(found, expected, "{movement:?} after {milliseconds}");
        }
    }
}
