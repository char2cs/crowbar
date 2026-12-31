mod act;
mod answers;
mod camera;
mod ending;
mod paint;
mod rhythm;
#[cfg(test)]
pub(crate) mod test_support;

use std::time::Instant;

use gpui::{
    AppContext as _, Context, Entity, EventEmitter, IntoElement, Render, Subscription, Window,
};
use sheet::{Element, Frame};
use stage::{Slide, Spring};
use transport::PairingLink;
use ui::{CubicBezier, Glide, TextInput, TextInputStyle};

use crate::event::Event;
use crate::journey::Journey;
use crate::journey::step::Step;
use crate::meeting::Meeting;
use crate::meeting::connected::Connected;
use crate::parts::Parts;
use crate::parts::start::Start;
use crate::view::camera::filming::Filming;
use crate::view::ending::Ending;
use crate::view::paint::papers::Papers;
use crate::view::paint::part::sights::Sights;

const PLACEHOLDER: &str = "studio-mac.local";
const KEYBOARD_CURVE: CubicBezier = CubicBezier::new(0.2, 0.8, 0.2, 1.0);
const KEYBOARD_MOVE: std::time::Duration = std::time::Duration::from_millis(340);

pub struct View {
    parts: Parts,
    journey: Journey,
    meeting: Meeting,
    filming: Filming,
    address: Entity<TextInput>,
    code: Entity<TextInput>,
    handed_in: String,
    typing: Option<Step>,
    connected: Option<Connected>,
    picked: Slide,
    question: Option<PairingLink>,
    keyboard: Glide,
    papers: Papers,
    sights: Sights,
    slot: Option<Frame>,
    born: Option<Instant>,
    ending: Ending,
    _heard: [Subscription; 2],
}

impl std::fmt::Debug for View {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("View")
            .field("journey", &self.journey)
            .field("ending", &self.ending)
            .finish_non_exhaustive()
    }
}

impl EventEmitter<Event> for View {}

impl View {
    pub fn new(
        parts: Parts,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let field = |hint: &'static str, cx: &mut Context<'_, TextInput>| {
            TextInput::new(hint, cx).style(TextInputStyle::Typed)
        };
        let address = cx.new(|cx| field(PLACEHOLDER, cx));
        let code = cx.new(|cx| field("", cx));
        let heard = [
            cx.subscribe(&address, Self::hear_address),
            cx.subscribe(&code, Self::hear_code),
        ];
        Self {
            journey: first_page(&parts.start),
            parts,
            meeting: Meeting::default(),
            filming: Filming::default(),
            address,
            code,
            handed_in: String::new(),
            typing: None,
            connected: None,
            picked: Slide::resting(0.0, Spring::Page),
            question: None,
            keyboard: Glide::resting(0.0, KEYBOARD_MOVE, KEYBOARD_CURVE),
            papers: Papers::blank(cx),
            sights: Sights::default(),
            slot: None,
            born: None,
            ending: Ending::Open,
            _heard: heard,
        }
    }

    #[must_use]
    pub fn elements(&self) -> Vec<Element> {
        self.sights.told()
    }

    pub fn set_slot(
        &mut self,
        slot: Frame,
        cx: &mut Context<'_, Self>,
    ) {
        self.slot = Some(slot);
        cx.notify();
    }

    pub fn refresh(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        cx.notify();
    }
}

fn first_page(start: &Start) -> Journey {
    match start {
        Start::First => Journey::begin(Step::Welcome, 1.0),
        Start::Add { .. } | Start::Again { .. } | Start::Link { .. } => {
            Journey::begin(Step::Scan, 0.0)
        },
    }
}

impl Render for View {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let now = self.keep_time(window, cx);
        self.sights.clear();
        self.painted(now, window, cx)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::view::test_support::opened::{Device, Opened, PHONE, UPRIGHT, WIDE};

    const STEPS: [Step; 3] = [Step::Welcome, Step::Scan, Step::Address];

    fn stays_inside(
        opened: &mut Opened<'_>,
        (width, height): Device,
    ) {
        opened.resize((width, height));
        let told = opened.elements();
        assert_ne!(told, []);
        for element in told {
            let frame = element.frame;
            let is_inside = frame.x >= 0.0 && frame.x + frame.width <= width;
            let is_seen = frame.y >= 0.0 && frame.y + frame.height <= height;
            let is_there = frame.width > 0.0 && frame.height > 0.0;
            assert!(is_inside && is_seen && is_there, "{width}: {element:?}");
        }
    }

    fn stays_on_every_device(opened: &mut Opened<'_>) {
        for device in [PHONE, WIDE, UPRIGHT] {
            stays_inside(opened, device);
        }
    }

    #[gpui::test]
    fn every_page_fits_the_phone_and_the_ipad_both_ways(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        for step in STEPS {
            opened.stand_at(step);
            stays_on_every_device(&mut opened);
        }
    }

    #[gpui::test]
    fn on_a_wide_ipad_the_words_are_left_and_the_camera_right(cx: &mut TestAppContext) {
        const CASES: [(Device, bool); 3] = [(WIDE, true), (UPRIGHT, false), (PHONE, false)];
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        for (device, wanted) in CASES {
            opened.resize(device);
            let (note, camera) = (opened.frame_of("note"), opened.frame_of("camera"));
            assert_eq!(note.x + note.width <= camera.x, wanted, "{device:?}");
            assert_eq!(note.y >= camera.y + camera.height, !wanted, "{device:?}");
        }
    }
}
