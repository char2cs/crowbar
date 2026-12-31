use settings::PageId;
use sheet::{Alert, Answer, Button, Request, Role};

use crate::phone::shown::phone_view::PhoneView;

const ALERT: &str = "approval";
const OPEN: &str = "open";

impl PhoneView {
    pub(crate) fn ask_approval(
        &mut self,
        extension: String,
        message: String,
    ) {
        let button = |id: &str, title: &str, role| Button {
            id: id.to_owned(),
            title: title.to_owned(),
            role,
            enabled: true,
        };
        self.ports.voice.say(&Request::Alert(Alert {
            id: ALERT.to_owned(),
            title: "Needs approval".to_owned(),
            message: Some(message),
            field: None,
            buttons: vec![
                button("cancel", "OK", Role::Cancel),
                button(OPEN, "Open Settings", Role::Main),
            ],
        }));
        self.panels.approval = Some(extension);
    }

    pub(super) fn answer_the_approval(
        &mut self,
        answer: &Answer,
    ) {
        let Answer::PressButton { alert, button, .. } = answer else {
            return;
        };
        let asked = self.panels.approval.take_if(|_| alert == ALERT);
        if let Some(extension) = asked.filter(|_| button == OPEN) {
            self.open_settings(Some(PageId::of_extension(&extension)));
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use store::Outcome;

    use crate::phone::shown::phone_view::panels::test_support::{at_home, pages};

    #[gpui::test]
    fn what_needs_approval_leads_to_the_extension_s_settings(cx: &mut TestAppContext) {
        let asked = Outcome::NeedsApproval {
            extension: "notes".to_owned(),
            message: "Notes wants to start agents.".to_owned(),
        };
        for (button, page) in [("Open Settings", Some("extension-notes")), ("OK", None)] {
            let mut opened = at_home(cx);
            opened.send(asked.clone());
            opened.press_alert(button, None);
            assert_eq!(pages(&opened).last().map(String::as_str), page, "{button}");
        }
    }
}
