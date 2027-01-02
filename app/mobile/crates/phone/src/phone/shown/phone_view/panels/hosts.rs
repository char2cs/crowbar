use gpui::{App, Pixels, Point};
use sheet::{Answer, Frame, HeldRow};
use ui::radius;

use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn host_at(
        &self,
        at: Point<Pixels>,
        cx: &App,
    ) -> Option<HeldRow> {
        let (host, frame) = self.stage.read(cx).host_at(at)?;
        let (id, menu) = self.panels.hosts.menu(host.as_str())?;
        let frame = Frame {
            x: frame.origin.x.into(),
            y: frame.origin.y.into(),
            width: frame.size.width.into(),
            height: frame.size.height.into(),
        };
        Some(HeldRow {
            id,
            frame,
            corner: radius::LG.into(),
            groups: vec![menu],
            movable: false,
        })
    }

    pub(super) fn tell_the_hosts(
        &mut self,
        answer: &Answer,
    ) {
        if let Err(error) = self.panels.hosts.hear(answer) {
            self.ports.fail(&error.to_string());
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{Line, Record, RecordAction, RecordCommand};
    use sheet::HeldRow;

    use crate::phone::shown::phone_view::panels::test_support::at_home;
    use crate::phone::shown::test_support::opened::Opened;

    const HOST: &str = "host-devbox";
    const WHERE: &str = "devbox:3737 \u{b7} Offline";

    fn away() -> Record {
        let confirm = settings::Confirm::new("Revoke devbox?", "It forgets us.", "Revoke");
        Record::new("devbox", "devbox")
            .line(Line::plain(WHERE))
            .renamable()
            .action(RecordAction::text("revoke", "Revoke").confirm(confirm))
            .held(RecordAction::text("reconnect", "Connect again"))
    }

    fn run(action: &str) -> RecordCommand {
        let action = action.to_owned();
        RecordCommand::Run { action }
    }

    fn done(command: RecordCommand) -> (String, String, RecordCommand) {
        ("hosts".to_owned(), "devbox".to_owned(), command)
    }

    fn beside_the_strip(cx: &mut TestAppContext) -> Opened {
        let mut opened = at_home(cx);
        opened.know_hosts(vec![Record::new("local", "Mac"), away()]);
        opened.open_the_hosts();
        opened
    }

    #[gpui::test]
    fn a_held_host_has_the_menu_of_its_record(cx: &mut TestAppContext) {
        let mut opened = beside_the_strip(cx);
        let frame = opened.part(HOST);
        let held: HeldRow = opened.held(HOST).expect("a menu");
        assert_eq!((held.id.as_str(), held.movable), (HOST, false));
        assert!((held.frame.width - f32::from(frame.size.width)).abs() < 0.5);
        let heading = held.groups[0].title.as_deref();
        assert_eq!(heading, Some(WHERE));
        assert_eq!(opened.held("host-local"), None, "it offers nothing");
    }

    #[gpui::test]
    fn what_is_picked_for_a_host_is_asked_first_where_it_must_be(cx: &mut TestAppContext) {
        type Case = (&'static str, Option<&'static str>, RecordCommand);
        let to = "Garage".to_owned();
        let cases: [Case; 2] = [
            ("Revoke", None, run("revoke")),
            (
                "Rename\u{2026}",
                Some("Garage"),
                RecordCommand::Rename { to },
            ),
        ];
        for (entry, text, command) in cases {
            let mut opened = beside_the_strip(cx);
            opened.pick(HOST, entry);
            opened.press_alert("Cancel", None);
            opened.pick(HOST, entry);
            assert_eq!(opened.host_commands(), [], "{entry} is asked first");
            opened.press_alert(entry.trim_end_matches('\u{2026}'), text);
            assert_eq!(opened.host_commands(), [done(command)], "{entry}");
        }
    }

    #[gpui::test]
    fn a_host_connects_again_without_a_question(cx: &mut TestAppContext) {
        let mut opened = beside_the_strip(cx);
        opened.pick(HOST, "Connect again");
        assert_eq!(opened.host_commands(), [done(run("reconnect"))]);
    }

    #[gpui::test]
    fn a_host_that_was_held_is_not_pressed(cx: &mut TestAppContext) {
        let mut opened = beside_the_strip(cx);
        let at = opened.part(HOST).center();
        opened.rest_a_finger(at);
        assert!(opened.held(HOST).is_some());
        opened.touch((3, gpui::TouchPhase::Ended), at);
        opened.settle();
        assert!(!opened.asked(&sidebar::Command::SelectHost("devbox".into())));
    }

    #[gpui::test]
    fn what_a_host_refuses_is_told(cx: &mut TestAppContext) {
        let mut opened = beside_the_strip(cx);
        opened.refuse_settings();
        opened.pick(HOST, "Connect again");
        assert!(opened.problem().is_some());
    }

    #[gpui::test]
    fn a_host_that_is_gone_has_no_menu_and_takes_no_answer(cx: &mut TestAppContext) {
        let mut opened = beside_the_strip(cx);
        opened.know_hosts(Vec::new());
        assert_eq!(opened.held(HOST), None);
        opened.tell(r#"{"kind":"pickEntry","menu":"host-devbox","entry":"reconnect"}"#);
        assert_eq!(opened.host_commands(), []);
    }
}
