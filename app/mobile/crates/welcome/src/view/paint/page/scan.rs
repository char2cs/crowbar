use gpui::{AnyElement, Context, Div, StatefulInteractiveElement as _};

use crate::view::View;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::part::weight::Weight;
use crate::view::paint::part::wide_button::WideButton;
use crate::view::paint::part::words::{note, with_command};

pub(crate) const NO_CAMERA: &str = "Allow it for Crowbar in iOS Settings, or type the address.";
pub(crate) const CAMERA_OFF: &str = "The camera is off";
const TITLE: &str = "Scan the code";
const HOW: (&str, &str, &str) = (
    "On the computer, open Settings, then Devices, and press Add a device. No screen there? Run ",
    "crowbar pair",
    ".",
);

impl View {
    pub(super) fn scan_page(
        &self,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let place = drawing.easel.layout.at(|blocks| blocks.under_camera);
        let heading = drawing.heading(&self.scan_title());
        let texts = drawing.titled(heading, self.scan_words(drawing), place);
        let again = self.can_retry().then(|| {
            let again = WideButton::new("again", "Try again", Weight::Main);
            let press = cx.listener(|view, _, _, cx| view.join(cx));
            drawing.button(again).on_click(press)
        });
        let by_hand = (!self.meeting.is_busy()).then(|| {
            let by_hand = WideButton::new("type", "Type the address", Weight::Quiet);
            let press = cx.listener(|view, _, _, cx| view.type_address(cx));
            drawing.button(by_hand).on_click(press)
        });
        let buttons = again.into_iter().chain(by_hand);
        vec![texts, drawing.foot(2.0, buttons)]
    }

    fn scan_title(&self) -> String {
        let name = self.meeting.name();
        if let Some(trouble) = self.meeting.trouble {
            return trouble.title(&name);
        }
        if self.meeting.computer.is_some() {
            return name;
        }
        if self.filming.is_refused() {
            return CAMERA_OFF.to_owned();
        }
        TITLE.to_owned()
    }

    fn scan_words(
        &self,
        drawing: &Drawing<'_>,
    ) -> Div {
        if let Some(trouble) = self.meeting.trouble {
            return drawing.warning(trouble.reason());
        }
        if self.meeting.computer.is_some() {
            return drawing.waiting("Connecting");
        }
        if self.filming.is_refused() {
            return drawing.words(NO_CAMERA);
        }
        let look = drawing.look;
        let how = note(with_command(HOW, look), look.quiet);
        let (before, command, after) = HOW;
        drawing.noted_words(how, &[before, command, after].concat())
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::journey::step::Step;
    use crate::view::test_support::opened::{Opened, PHONE, UPRIGHT, WIDE};

    #[gpui::test]
    fn it_says_where_the_code_is_and_leaves_room_for_the_way_on(cx: &mut TestAppContext) {
        const HOW: &str = "On the computer, open Settings, then Devices, and press Add a device. No screen there? Run crowbar pair.";
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        assert_eq!(opened.label_of("title"), "Scan the code");
        assert_eq!(opened.label_of("note"), HOW);
        for device in [PHONE, WIDE, UPRIGHT] {
            opened.resize(device);
            opened.one_under_the_other(&["title", "note", "type"]);
        }
    }
}
