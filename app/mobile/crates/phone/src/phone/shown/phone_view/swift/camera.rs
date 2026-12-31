use sheet::{Alert, Answer, Button, Request, Role};

use crate::phone::shown::phone_view::PhoneView;

const ALERT: &str = "camera-off";
const OPEN: &str = "open";

impl PhoneView {
    pub(crate) fn tell_the_camera_is_off(&self) {
        if self.arrival.is_some() {
            return;
        }
        let button = |id: &str, title: &str, role| Button {
            id: id.to_owned(),
            title: title.to_owned(),
            role,
            enabled: true,
        };
        self.ports.voice.say(&Request::Alert(Alert {
            id: ALERT.to_owned(),
            title: "The camera is off".to_owned(),
            message: Some("Allow the camera for Crowbar in Settings.".to_owned()),
            field: None,
            buttons: vec![
                button("cancel", "Cancel", Role::Cancel),
                button(OPEN, "Open Settings", Role::Main),
            ],
        }));
    }

    pub(crate) fn answer_the_camera(
        &self,
        answer: &Answer,
    ) {
        let Answer::PressButton { alert, button, .. } = answer else {
            return;
        };
        if alert == ALERT && button == OPEN {
            self.ports.voice.say(&Request::OpenIosSettings);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::Request;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const REFUSED: &str = r#"{"kind":"cameraRefused"}"#;

    fn opens_ios_settings(opened: &Opened) -> bool {
        let last = opened.spoken.last(|said| Some(said.clone()));
        last == Some(Request::OpenIosSettings)
    }

    #[gpui::test]
    fn a_refused_camera_leads_to_the_settings_of_ios(cx: &mut TestAppContext) {
        for (button, leads) in [("Open Settings", true), ("Cancel", false)] {
            let mut opened = open(cx, (Route::default(), px(402.0)));
            opened.tell(REFUSED);
            assert_eq!(opened.alert().expect("an alert").title, "The camera is off");
            opened.press_alert(button, None);
            assert_eq!(opens_ios_settings(&opened), leads, "{button}");
        }
    }

    #[gpui::test]
    fn the_first_launch_tells_it_on_its_own_page(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.open_the_hosts();
        opened.press_part("rail-add-host");
        opened.tell(REFUSED);
        assert_eq!(opened.alert(), None);
    }
}
