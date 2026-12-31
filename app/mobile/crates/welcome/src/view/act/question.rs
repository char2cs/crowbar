use gpui::Context;
use sheet::{Alert, Button, Request, Role};
use transport::PairingLink;

use crate::journey::step::Step;
use crate::meeting::computer::name_in;
use crate::meeting::introduction::Introduction;
use crate::view::View;
use crate::view::act::decision::{CONNECT, Decision};
use crate::view::ending::Ending;

const QUESTION: &str = "pairing-link-";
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
        self.asked += 1;
        let id = format!("{QUESTION}{}", self.asked);
        let question = Alert {
            id: id.clone(),
            title: format!("Connect to {}?", name_in(&link)),
            message: None,
            field: None,
            buttons: vec![
                button(CANCEL, "Cancel", Role::Cancel),
                button(CONNECT, "Connect", Role::Main),
            ],
        };
        self.questions.insert(id, link);
        Self::show(Request::Alert(question), cx);
    }

    pub(in crate::view) fn decide(
        &mut self,
        (question, decision): (&str, Decision),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(link) = self.questions.remove(question) else {
            return;
        };
        let is_unopened = self.journey.open.target() < OPEN && self.questions.is_empty();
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
        self.meet(Introduction::Sent(Box::new(link)), cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Answer;

    use super::*;
    use crate::view::test_support::opened::{LINK, Opened};

    fn questions(opened: &Opened<'_>) -> Vec<String> {
        let asked = opened.requests().into_iter();
        let titles = asked.filter_map(|request| match request {
            Request::Alert(alert) => Some(alert.title),
            _ => None,
        });
        titles.collect()
    }

    const OTHER: &str = "crowbar://pair?a=127.0.0.1:2&c=482914&f=cdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd&n=Laptop";

    fn asked(opened: &Opened<'_>) -> Vec<String> {
        let asked = opened.requests().into_iter();
        let ids = asked.filter_map(|request| match request {
            Request::Alert(alert) => Some(alert.id),
            _ => None,
        });
        ids.collect()
    }

    fn open_link(
        opened: &mut Opened<'_>,
        link: &str,
    ) -> String {
        opened.answer(&Answer::OpenLink {
            link: link.to_owned(),
        });
        asked(opened).pop().expect("a question")
    }

    fn connect(
        opened: &mut Opened<'_>,
        question: &str,
    ) {
        opened.answer(&Answer::PressButton {
            alert: question.to_owned(),
            button: CONNECT.to_owned(),
            text: None,
        });
        opened.settle();
    }

    fn computer(opened: &Opened<'_>) -> String {
        opened
            .view
            .read_with(opened.cx, |view, _| view.meeting.name())
    }

    #[gpui::test]
    fn the_question_on_the_screen_counts_while_another_link_is_tried(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        let first = open_link(&mut opened, LINK);
        connect(&mut opened, &first);
        assert_eq!(computer(&opened), "Studio Mac");
        let second = open_link(&mut opened, OTHER);
        connect(&mut opened, &second);
        assert_eq!(computer(&opened), "Laptop");
        assert!(opened.is_connecting());
    }

    #[gpui::test]
    fn each_of_two_questions_over_each_other_is_about_its_own_link(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        let below = open_link(&mut opened, LINK);
        let above = open_link(&mut opened, OTHER);
        connect(&mut opened, &above);
        assert_eq!(computer(&opened), "Laptop");
        connect(&mut opened, &below);
        assert_eq!(computer(&opened), "Studio Mac");
    }

    #[gpui::test]
    fn a_link_that_is_refused_leaves_the_page_as_it_was(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        opened.answer(&Answer::OpenLink {
            link: "crowbar://elsewhere".to_owned(),
        });
        assert!(questions(&opened).is_empty(), "it is no pairing link");
        let alert = open_link(&mut opened, LINK);
        assert_eq!(questions(&opened), ["Connect to Studio Mac?"]);
        assert!(!opened.is_connecting(), "nobody has said yes");
        opened.answer(&Answer::PressButton {
            alert,
            button: CANCEL.to_owned(),
            text: None,
        });
        opened.settle();
        assert!(opened.shows("address"));
    }
}
