mod arrival_cover;
mod arrived_spaces;
mod begin;
mod hear;
mod part_place;

use gpui::{App, Entity, Subscription};
use protocol::HostId;
use sheet::Frame;
use transport::PairingLink;
use ui::Appearance;

#[derive(Debug)]
pub(crate) struct Arrival {
    view: Entity<welcome::View>,
    lands_in: Option<(HostId, String)>,
    _heard: Subscription,
}

impl Arrival {
    pub(crate) fn refresh(
        &self,
        cx: &mut App,
    ) {
        self.view.update(cx, welcome::View::refresh);
    }

    fn ask_about(
        &self,
        link: PairingLink,
        cx: &mut App,
    ) {
        self.view.update(cx, |view, cx| view.ask_about(link, cx));
    }

    fn land_on(
        &self,
        slot: Frame,
        cx: &mut App,
    ) {
        self.view.update(cx, |view, cx| view.set_slot(slot, cx));
    }

    pub(crate) fn takes_slide(
        &self,
        (across, along): (f32, f32),
        cx: &App,
    ) -> bool {
        let movement = sheet::Point {
            x: across,
            y: along,
        };
        self.view.read(cx).takes_slide(movement)
    }

    pub(crate) fn ground(
        &self,
        cx: &App,
    ) -> Appearance {
        self.view.read(cx).ground(cx)
    }

    pub(crate) fn step(
        &self,
        cx: &App,
    ) -> welcome::Step {
        self.view.read(cx).step()
    }

    pub(crate) fn is_busy(
        &self,
        cx: &App,
    ) -> bool {
        self.view.read(cx).is_busy(cx)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::Request;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    const TO_THE_RIGHT: &str = r#"{"kind":"findSwipe","at":{"x":120,"y":400},"movement":{"x":12,"y":0},"across":{"before":0,"after":0},"along":{"before":0,"after":0}}"#;
    const ON_A_ROW: &str = r#"{"kind":"findRow","at":{"x":120,"y":300}}"#;

    #[gpui::test]
    fn a_finger_belongs_to_the_welcome_while_it_is_open(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.open_the_hosts();
        opened.press_part("rail-add-host");
        let begins = Some(Request::Swipe { begins: true });
        assert_eq!(opened.ear.asked(TO_THE_RIGHT), begins);
        let nothing = Some(Request::Row { row: None });
        assert_eq!(opened.ear.asked(ON_A_ROW), nothing);
        opened.unpair();
        let mut first = opened.open_again(cx);
        first.unpair();
        first.settle();
        let begins = Some(Request::Swipe { begins: false });
        assert_eq!(first.ear.asked(TO_THE_RIGHT), begins, "nowhere to go back");
    }
}
