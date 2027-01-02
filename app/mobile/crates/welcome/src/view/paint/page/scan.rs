use gpui::{AnyElement, Context, Div, StatefulInteractiveElement as _};

use crate::view::View;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::part::weight::Weight;
use crate::view::paint::part::wide_button::{WideButton, below, beside};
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
        let place = drawing.easel.layout.under_camera();
        let texts = drawing.titled(&self.scan_title(), self.scan_words(drawing), place);
        let is_idle = !self.meeting.is_busy();
        let settings = (is_idle && self.filming.is_refused() && !self.can_retry())
            .then(|| beside([Self::settings(drawing, Weight::Main, cx)], drawing.look));
        let again = self.again(drawing, cx);
        let by_hand = is_idle.then(|| {
            let by_hand = WideButton::new("type", "Type the address", Weight::Quiet);
            let press = cx.listener(|view, _, _, cx| view.type_address(cx));
            beside([drawing.button(by_hand).on_click(press)], drawing.look)
        });
        let buttons = [settings, again, by_hand].into_iter().flatten();
        drawing.laid(vec![texts], Some((2.0, below(buttons))))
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
        let how = note(with_command(HOW, look), look.quiet, look);
        let (before, command, after) = HOW;
        drawing.noted_words(how, &[before, command, after].concat())
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::journey::step::Step;
    use crate::meeting::computer::Computer;
    use crate::meeting::introduction::Introduction;
    use crate::meeting::trouble::Trouble;
    use crate::view::test_support::opened::{Device, Opened, PHONE, UPRIGHT, WIDE};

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

    #[gpui::test]
    fn the_way_to_the_settings_fits_beside_the_others(cx: &mut TestAppContext) {
        const CASES: [(Device, Option<Trouble>); 4] = [
            (PHONE, None),
            (WIDE, None),
            (PHONE, Some(Trouble::NoLocalNetwork)),
            (UPRIGHT, Some(Trouble::NoLocalNetwork)),
        ];
        let known = Introduction::Address {
            endpoint: "mac:3737".to_owned(),
            fingerprint: String::new(),
        };
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        opened.change(|view, _| view.filming.refuse());
        for (device, trouble) in CASES {
            let met = trouble.map(|_| Computer::known_by(known.clone()));
            opened.change(|view, _| view.meeting.computer = met);
            opened.change(|view, _| view.meeting.trouble = trouble);
            opened.resize(device);
            opened.one_under_the_other(&["title", "note", "settings", "type"]);
        }
    }
}
