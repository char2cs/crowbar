use gpui::Context;
use sheet::{ElementState, Face};

use crate::look::thing::Thing;
use crate::view::View;
use crate::view::carry::door::Door;
use crate::view::draw::header::{BACK, HOSTS};
use crate::view::event::Event;

const SIDEBAR: &str = "SidebarToggle";
const CARET: &str = "CaretLeft";
const HOME: u16 = 0;

impl View {
    #[must_use]
    pub fn leading(
        &self,
        level: u16,
    ) -> Face {
        let share = self.share_of_the_header();
        if level == HOME {
            return Face::new(HOSTS, SIDEBAR).seen_by(share);
        }
        let carried = self.carried.as_ref();
        let aim = carried.and_then(|carried| carried.aim.as_ref());
        let takes_the_row = aim.is_some_and(|aim| aim.door == Some(Door::Back));
        Face::new((&Thing::Back.id(), BACK), CARET)
            .in_state(takes_the_row.then_some(ElementState::Selected))
            .seen_by(share)
    }

    pub fn press(
        &mut self,
        button: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if button == HOSTS.0 {
            return cx.emit(Event::OpenHosts);
        }
        self.go_back(cx);
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, point, px};
    use sheet::Phase;
    use stage::Gesture;

    use super::*;
    use crate::test_support::screen::Screen;

    fn faces(screen: &Screen<'_>) -> [Face; 2] {
        screen
            .view
            .read_with(screen.cx, |view, _| [0, 1].map(|level| view.leading(level)))
    }

    #[gpui::test]
    fn the_hosts_are_opened_from_home_and_a_page_has_the_way_back(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let [home, page] = faces(&screen);
        assert_eq!((&*home.id, &*page.id), ("hosts", "back"));
        screen.press("hosts");
        assert_eq!(screen.last(), Some(Event::OpenHosts));
        screen.press("row home ideas");
        let is_there = |id: &str, screen: &mut Screen<'_>| {
            screen.elements().iter().any(|element| element.id == id)
        };
        assert!(!is_there("hosts", &mut screen) && is_there("back", &mut screen));
        screen.press("back");
        assert_eq!(screen.last(), Some(Event::OpenLevel { level: 0 }));
    }

    #[gpui::test]
    fn the_button_goes_while_one_searches(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        assert!(faces(&screen).iter().all(|face| face.share() >= 1.0));
        screen.swipe(Gesture::Search, point(px(0.0), px(180.0)));
        assert!(faces(&screen).iter().all(|face| face.share() <= 0.0));
    }

    #[gpui::test]
    fn the_way_back_shows_that_it_takes_a_carried_row(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("row home ideas");
        let row = screen.part_of("row home game", 0.5);
        let back = screen.part_of("back", 0.5);
        for (at, phase, states) in [
            (row, Phase::Began, &[][..]),
            (back, Phase::Moved, &[ElementState::Selected]),
            (row, Phase::Moved, &[]),
        ] {
            screen.carry("row home game", at, phase);
            screen.wait(Duration::ZERO);
            assert_eq!(faces(&screen)[1].states, states, "{phase:?}");
        }
    }
}
