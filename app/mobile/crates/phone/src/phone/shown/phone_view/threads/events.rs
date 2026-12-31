use gpui::{Context, Window};
use sheet::Request;
use sidebar::RowId;
use threadview::Event;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::said::problem::problem;

impl PhoneView {
    pub(crate) fn hear_threads(
        &mut self,
        event: &Event,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            Event::OpenThread { space, row } => {
                self.open_thread((space.as_str(), row.as_str()), window, cx);
                self.give_the_keyboard_to_the_shown_page(window, cx);
            },
            Event::OpenPage { space, row } => {
                self.open_page((space.as_str(), row.as_str()), window, cx);
                self.give_the_keyboard_to_the_shown_page(window, cx);
            },
            Event::CloseDialog => self.take_down_the_dialog(cx),
            Event::FollowUp {
                extension,
                space,
                then,
            } => self.follow_the_dialog((extension, space.as_deref(), then), window, cx),
            Event::OpenDialog(opening) => self.open_dialog(opening, window, cx),
            Event::Follow(outcome) => self.hear_outcome((**outcome).clone(), window, cx),
            Event::PairAgain { host } => Self::pair_again(host, window, cx),
            Event::EditTheme { space } => self.open_theme(space, window, cx),
            Event::OpenHosts => self
                .stage
                .update(cx, |stage, cx| stage.open_strip(window, cx)),
            Event::OpenLevel { level } => self
                .stage
                .update(cx, |stage, cx| stage.open_level(*level, window, cx)),
            Event::NewThread { command } => self.ports.ask(command.clone()),
            Event::Held { rows } => self.leave_what_goes(rows, window, cx),
            Event::Ask(request) if **request == Request::HideKeyboard => window.blur(cx),
            Event::Ask(request) => self.ports.voice.say(request),
            Event::Problem { title, reason } => {
                self.ports.voice.say(&problem((title, reason)));
            },
        }
    }

    fn leave_what_goes(
        &mut self,
        rows: &[RowId],
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let open = self.route.thread_id();
        if !rows.iter().any(|row| Some(row.as_str()) == open) {
            return;
        }
        self.leave_the_thread(window, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::Request;
    use sidebar::{Command, ProjectId, RowId};

    use stage::Page;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const PHONE: gpui::Pixels = px(402.0);

    fn at_a_row(
        opened: &mut Opened,
        id: &str,
    ) -> String {
        let at = opened.part(id).center();
        format!(
            r#""at":{{"x":{},"y":{}}}"#,
            f32::from(at.x),
            f32::from(at.y)
        )
    }

    #[gpui::test]
    fn a_row_opens_its_thread_and_a_folder_one_page_more(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        opened.press_part("row inv demo");
        opened.press_part("row inv folder");
        assert_eq!(opened.standing(), (Page::Threads, 2));
        let path = ["demo".to_owned(), "folder".to_owned()];
        assert_eq!(opened.route().path(), Some(("inv", &path[..])));
        opened.press_part("row inv child");
        assert_eq!(opened.standing(), (Page::Thread, 2));
        let route = opened.route();
        let thread = route.thread().expect("the thread");
        assert_eq!((&*thread.space, &*thread.id), ("inv", "child"));
        assert_eq!(opened.read(), Some("child".to_owned()));
    }

    #[gpui::test]
    fn the_button_in_the_list_opens_the_hosts(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        opened.press_part("hosts");
        assert!(opened.left_of("page-threads") > px(0.0));
    }

    #[gpui::test]
    fn a_held_row_shows_its_menu_and_what_is_picked_is_asked(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        opened.press_part("row inv demo");
        opened.pick("row inv folder", "Rename");
        opened.press_alert("Rename", Some("Tools"));
        assert!(opened.asked(&Command::Rename {
            row: RowId::from("folder"),
            name: "Tools".to_owned(),
        }));
    }

    #[gpui::test]
    fn where_another_page_lies_no_row_is_held(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        let at = at_a_row(&mut opened, "row inv demo");
        opened.hear_outcome("chat");
        opened.settle();
        let asked = opened.ear.asked(&format!(r#"{{"kind":"findRow",{at}}}"#));
        assert_eq!(asked, Some(Request::Row { row: None }));
    }

    #[gpui::test]
    fn a_carried_row_lands_where_it_is_let_go(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        opened.press_part("row inv demo");
        let from = at_a_row(&mut opened, "row inv chat");
        let to = at_a_row(&mut opened, "row inv folder");
        for (at, phase) in [(&from, "began"), (&to, "moved"), (&to, "ended")] {
            opened.tell(&format!(
                r#"{{"kind":"carry","row":"row inv chat",{at},"phase":"{phase}"}}"#
            ));
            opened.wait(std::time::Duration::ZERO);
        }
        assert!(opened.asked_any(|command| matches!(command, Command::Drop { .. })));
    }

    #[gpui::test]
    fn an_open_thread_that_is_deleted_is_left(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(1210.0)));
        opened.press_part("row inv demo");
        opened.press_part("row inv chat");
        assert!(opened.route().thread().is_some());
        opened.pick("row inv chat", "Remove");
        assert_eq!(opened.route().thread(), None);
        assert_eq!(opened.read(), None);
    }

    #[gpui::test]
    fn another_space_is_the_store_s_to_open(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        opened.press_part("space website");
        assert!(opened.asked(&Command::SelectProject(ProjectId::from("website"))));
    }
}
