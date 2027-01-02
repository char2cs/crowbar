use gpui::Context;
use sheet::{Alert, Button, Request, Role};
use transport::PairingLink;

use crate::event::Event;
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
    pub fn ask_about(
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
        let is_dropped = !self.is_entered() && self.questions.is_empty();
        match decision {
            Decision::Connect if self.ending == Ending::Open => self.follow_link(link, cx),
            Decision::Cancel if is_dropped => self.drop_out(cx),
            Decision::Connect | Decision::Cancel => {},
        }
    }

    fn is_entered(&self) -> bool {
        self.journey.open.target() >= OPEN
    }

    fn drop_out(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.ending = Ending::Over;
        cx.emit(Event::Closed);
    }

    fn follow_link(
        &mut self,
        link: PairingLink,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.is_entered() {
            let (now, motion) = Self::clock(cx);
            self.journey.open.go(OPEN, now, motion);
            cx.emit(Event::Entered);
        }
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
    use crate::parts::start::Start;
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
        opened.open_link(link);
        asked(opened).pop().expect("a question")
    }

    fn connect(
        opened: &mut Opened<'_>,
        question: &str,
    ) {
        press(opened, (question.to_owned(), CONNECT));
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

    fn press(
        opened: &mut Opened<'_>,
        (alert, button): (String, &str),
    ) {
        opened.answer(&Answer::PressButton {
            alert,
            button: button.to_owned(),
            text: None,
        });
    }

    #[gpui::test]
    fn what_a_link_opens_comes_in_once_someone_agrees_and_not_before(cx: &mut TestAppContext) {
        for (button, told) in [(CONNECT, Event::Entered), (CANCEL, Event::Closed)] {
            let mut opened = Opened::with(Start::Link, cx);
            let question = open_link(&mut opened, LINK);
            opened.settle();
            assert_eq!(opened.events().len(), 1, "it only asks");
            press(&mut opened, (question, button));
            assert_eq!(opened.events().get(1), Some(&told), "{button}");
        }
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
        let alert = open_link(&mut opened, LINK);
        assert_eq!(questions(&opened), ["Connect to Studio Mac?"]);
        assert!(!opened.is_connecting(), "nobody has said yes");
        press(&mut opened, (alert, CANCEL));
        opened.settle();
        assert!(opened.shows("address"));
    }
}
