use gpui::Context;
use sheet::{Alert, Button, Request, Role};
use transport::PairingLink;

use crate::journey::step::Step;
use crate::meeting::computer::name_in;
use crate::view::View;
use crate::view::act::decision::{CONNECT, Decision};
use crate::view::ending::Ending;

pub(crate) const QUESTION: &str = "pairing-link";
const CANCEL: &str = "cancel";
const OPEN: f32 = 1.0;

impl View {
    pub(in crate::view) fn open_link(
        &mut self,
        text: &str,
        cx: &mut Context<'_, Self>,
    ) {
        match PairingLink::parse(text) {
            Ok(link) => self.ask_about(link, cx),
            Err(error) => {
                tracing::info!(%error, "a link that opened the app is not a pairing link");
            },
        }
    }

    pub(in crate::view) fn ask_about(
        &mut self,
        link: PairingLink,
        cx: &mut Context<'_, Self>,
    ) {
        let button = |id: &str, title: &str, role| Button {
            id: id.to_owned(),
            title: title.to_owned(),
            role,
            enabled: true,
        };
        let question = Alert {
            id: QUESTION.to_owned(),
            title: format!("Connect to {}?", name_in(&link)),
            message: None,
            field: None,
            buttons: vec![
                button(CANCEL, "Cancel", Role::Cancel),
                button(CONNECT, "Connect", Role::Main),
            ],
        };
        self.question = Some(link);
        Self::show(Request::Alert(question), cx);
    }

    pub(in crate::view) fn decide(
        &mut self,
        decision: Decision,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(link) = self.question.take() else {
            return;
        };
        let is_unopened = self.journey.open.target() < OPEN;
        match decision {
            Decision::Connect if self.ending == Ending::Open => self.follow_link(link, cx),
            Decision::Cancel if is_unopened => self.cancel(cx),
            Decision::Connect | Decision::Cancel => {},
        }
    }

    fn follow_link(
        &mut self,
        link: PairingLink,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = Self::clock(cx);
        self.journey.open.go(OPEN, now, motion);
        if self.journey.step() != Step::Scan {
            self.scan(cx);
        }
        self.meet(link, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Answer;

    use super::*;
    use crate::view::test_support::opened::Opened;

    const LINK: &str = "crowbar://pair?a=127.0.0.1:1&c=482913&f=00&n=Studio%20Mac";

    fn questions(opened: &Opened<'_>) -> Vec<String> {
        let asked = opened.requests().into_iter();
        let titles = asked.filter_map(|request| match request {
            Request::Alert(alert) => Some(alert.title),
            _ => None,
        });
        titles.collect()
    }

    #[gpui::test]
    fn a_link_that_is_refused_leaves_the_page_as_it_was(cx: &mut TestAppContext) {
        let link = LINK.replace("f=00", &format!("f={}", "ab".repeat(32)));
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        opened.answer(&Answer::OpenLink {
            link: "crowbar://elsewhere".to_owned(),
        });
        assert!(questions(&opened).is_empty(), "it is no pairing link");
        opened.answer(&Answer::OpenLink { link });
        assert_eq!(questions(&opened), ["Connect to Studio Mac?"]);
        opened.answer(&Answer::PressButton {
            alert: QUESTION.to_owned(),
            button: CANCEL.to_owned(),
            text: None,
        });
        opened.settle();
        assert!(opened.shows("address"));
    }
}
