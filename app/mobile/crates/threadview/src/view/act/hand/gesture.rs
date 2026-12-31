use gpui::{Context, Pixels, Point, ScrollHandle, Window};
use sheet::Insets;
use sidebar::{Command, ProjectId};
use stage::{Gesture, List, Reach, Search, Track, Ways};

use crate::look::along::along;
use crate::look::thing::Thing;
use crate::page::search::finder::Finder;
use crate::view::View;
use crate::view::act::watch::movement;

const GIVE: f32 = 0.24;
const ONE: f32 = 1.0;

impl View {
    #[must_use]
    pub fn list(&self) -> List {
        let open = self.finder.is_open().then_some(Search::Open);
        List {
            space: self.shelf.at(),
            search: open.unwrap_or_default(),
        }
    }

    #[must_use]
    pub fn reach(
        &self,
        at: Point<Pixels>,
    ) -> Reach {
        let (before, after) = (0.0, 0.0);
        let Some(scroll) = self.scroll_under(at) else {
            return Reach { before, after };
        };
        let before = -f32::from(scroll.offset().y);
        Reach {
            before,
            after: f32::from(scroll.max_offset().y) - before,
        }
    }

    pub fn begin(
        &mut self,
        gesture: Gesture,
        cx: &mut Context<'_, Self>,
    ) {
        let now = self.clock.now();
        match gesture {
            Gesture::NextSpace => {
                let track = self.spaces_track();
                self.spaces.hold(track, now);
            },
            Gesture::Search => {
                self.look(cx);
                self.finder.slide.hold(Finder::track(), now);
            },
            Gesture::Back(_) | Gesture::Deeper(_) | Gesture::Strip => return,
        }
        self.follows = Some(gesture);
        cx.notify();
    }

    fn spaces_track(&self) -> Track {
        let last = along(self.shelf.spaces().len().saturating_sub(1));
        let at = along(self.shelf.at());
        let beside = ((at - ONE).max(0.0), (at + ONE).min(last));
        Track {
            give: (GIVE, GIVE),
            ..Track::between(beside, Ways::alike(self.width()))
        }
    }

    pub fn follow(
        &mut self,
        travelled: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        match self.follows {
            Some(Gesture::NextSpace) => self.spaces.follow(-f32::from(travelled.x)),
            Some(Gesture::Search) => self.finder.slide.follow(travelled.y.into()),
            _ => return,
        }
        cx.notify();
    }

    pub fn release(
        &mut self,
        speed: Point<Pixels>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = (self.clock.now(), movement(cx));
        match self.follows.take() {
            Some(Gesture::NextSpace) => {
                self.spaces.release(-f32::from(speed.x), now, motion);
                self.arrive(cx);
            },
            Some(Gesture::Search) => {
                let was = self.list().search;
                self.finder.slide.release(speed.y.into(), now, motion);
                self.search_settled(was, window, cx);
            },
            _ => {},
        }
        cx.notify();
    }

    pub(crate) fn width(&self) -> f32 {
        let Insets { left, right, .. } = self.stand.insets;
        let place = self.stand.levels.last();
        place.map_or(ONE, |place| (place.width - left - right).max(ONE))
    }

    #[must_use]
    pub fn space_blend(&self) -> Option<([ProjectId; 2], f32)> {
        let position = self.spaces.position(self.clock.now()).max(0.0);
        let mut spaces = self.shelf.spaces().iter().enumerate();
        let begins = |(at, _): &(usize, _)| (0.0..ONE).contains(&(position - along(*at)));
        let (at, from) = spaces.find(begins)?;
        let (_, to) = spaces.next()?;
        let come = position - along(at);
        (come > 0.0).then(|| ([from.id.clone(), to.id.clone()], come))
    }

    fn arrive(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let target = self.spaces.target();
        let mut listed = self.shelf.spaces().iter().enumerate();
        let reached = listed.find(|(at, _)| (along(*at) - target).abs() < f32::EPSILON);
        let Some(space) = reached.map(|(_, space)| space.id.clone()) else {
            return;
        };
        if self.shelf.active().is_some_and(|active| active.id == space) {
            return;
        }
        self.send(Command::SelectProject(space), cx);
    }

    fn scroll_under(
        &self,
        at: Point<Pixels>,
    ) -> Option<&ScrollHandle> {
        if self.finder.is_open() {
            return Some(&self.finder.scroll);
        }
        let spot = self.spot(self.stand.level)?;
        let lot = self.sights.of(&Thing::Lot);
        let is_working = lot.is_some_and(|lot| lot.bounds.contains(&at));
        if is_working {
            return self.lots.get(&spot.space);
        }
        self.scrolls.get(&spot)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px};

    use super::*;
    use crate::test_support::rows::home;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn a_swipe_brings_the_next_space_and_a_small_one_does_not(cx: &mut TestAppContext) {
        const CASES: [(f32, &str); 4] = [
            (-60.0, "home"),
            (-300.0, "work"),
            (-900.0, "work"),
            (300.0, "home"),
        ];
        let spaces = ["home", "work"].map(|name| (project("here", name), home()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        for (by, wanted) in CASES {
            screen.swipe(Gesture::NextSpace, point(px(by), px(0.0)));
            let active = screen.view.update(screen.cx, |view, _| view.spot(0));
            let space = active.map(|spot| spot.space);
            assert_eq!(space, Some(ProjectId::from(wanted)), "{by}");
        }
    }

    #[gpui::test]
    fn two_spaces_are_one_while_a_finger_is_between_them(cx: &mut TestAppContext) {
        let spaces = ["home", "work"].map(|name| (project("here", name), home()));
        let screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        for (by, is_between) in [(0.0, false), (-100.0, true), (100.0, false)] {
            let to = point(px(by), px(0.0));
            let view = &screen.view;
            view.update(screen.cx, |view, cx| view.begin(Gesture::NextSpace, cx));
            view.update(screen.cx, |view, cx| view.follow(to, cx));
            let blend = view.update(screen.cx, |view, _| view.space_blend());
            let ends = blend.map(|(ends, come)| (ends, come > 0.0 && come < 1.0));
            let both = ["home", "work"].map(ProjectId::from);
            assert_eq!(ends, is_between.then_some((both, true)), "{by}");
        }
    }
}
