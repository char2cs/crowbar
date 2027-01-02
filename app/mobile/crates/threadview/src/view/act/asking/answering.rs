use gpui::{Context, point, px};
use sheet::Answer;
use sidebar::{Command, Intent};

use crate::ask::asked::{Asked, PICTURE, again};
use crate::ask::browse::FOLDERS;
use crate::ask::menu::picked;
use crate::look::thing::Thing;
use crate::view::View;
use crate::view::event::Event;

impl View {
    pub fn answer(
        &mut self,
        answer: &Answer,
        cx: &mut Context<'_, Self>,
    ) {
        match answer {
            Answer::PickEntry { menu, entry } => self.picked((menu, entry), cx),
            Answer::PressButton {
                alert,
                button,
                text,
            } => {
                let text = text.as_deref().unwrap_or_default();
                self.pressed((alert, button), text, cx);
            },
            Answer::PickPlace { place } => self.pick_place(place, cx),
            Answer::Closed { id } if id == FOLDERS => self.browse = None,
            Answer::Carry { row, at, phase } => {
                self.carry(row, (point(px(at.x), px(at.y)), *phase), cx);
            },
            Answer::Landed => self.landed(cx),
            Answer::Keyboard { height, .. } => {
                self.keyboard = *height;
                cx.notify();
            },
            Answer::Picture { id, file } if id == PICTURE => self.set_picture(&file.path, cx),
            Answer::Closed { id } if id == PICTURE => self.pictured = None,
            Answer::NewThread => self.start_thread(cx),
            Answer::OpenRunning { row } => self.open_running(row, cx),
            Answer::SeekRunning { text } => {
                text.clone_into(&mut self.card.sought);
                self.card.forget();
                cx.notify();
            },
            Answer::RunningStands { height, raised } => {
                (self.card.height, self.card.raised) = (*height, *raised);
                cx.notify();
            },
            _ => {},
        }
    }

    fn open_running(
        &mut self,
        row: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(Thing::Row(space, row)) = Thing::named(row) {
            self.press_row((&space, &row, 0), cx);
        }
    }

    fn picked(
        &mut self,
        (menu, entry): (&str, &str),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(thing) = Thing::named(menu) else {
            return;
        };
        let entries = self.entries_of(&thing);
        let intent = entries.and_then(|entries| picked(&entries, entry));
        match (thing, intent) {
            (
                Thing::Space(space) | Thing::FoundSpace(space),
                Some(Intent::Send(Command::EditTheme)),
            ) => cx.emit(Event::EditTheme { space }),
            (_, Some(intent)) => self.perform(intent, cx),
            (_, None) => {},
        }
    }

    fn pressed(
        &mut self,
        (alert, button): (&str, &str),
        text: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self.asked.take_if(|(asked, _)| asked.is_answered_by(alert));
        let Some((asked, alert)) = shown else {
            return;
        };
        if let (Asked::Icon(space), PICTURE) = (&asked, button) {
            return self.pick_picture(space.clone(), cx);
        }
        match asked.clone().command(button, text) {
            Ok(None) => {},
            Ok(Some(command)) => self.run_or_send(command, cx),
            Err(wrong) => self.put((asked, again(alert, (text, wrong))), cx),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::{Command, Operation, OperationPhase, ProjectId, Row, RowId};
    use slotview::Action;
    use store::extensions::RowOpening;
    use store::footer::Mode;
    use store::{DraftThread, Outcome};

    use super::*;
    use crate::ask::asked::GO;
    use crate::test_support::rows::home;
    use crate::test_support::screen::Screen;
    use crate::view::event::Event;

    fn screen(cx: &mut TestAppContext) -> Screen<'_> {
        Screen::at_home(cx)
    }

    fn pick(
        screen: &mut Screen<'_>,
        id: &str,
        title: &str,
    ) {
        let at = screen.part_of(id, 0.5);
        let held = screen.view.update(screen.cx, |view, _| view.row_at(at));
        let held = held.expect("a row is under the finger");
        assert_eq!(held.id, id);
        let mut entries = held.groups.iter().flat_map(|group| &group.entries);
        let entry = entries.find(|entry| entry.title == title);
        let entry = entry.expect("the entry is there").id.clone();
        screen.answer(&Answer::PickEntry {
            menu: held.id,
            entry,
        });
    }

    #[gpui::test]
    fn a_name_is_asked_for_and_then_it_is_done(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let space = ProjectId::from("home");
        let folder = |within| Command::CreateNamedFolder {
            space: space.clone(),
            within,
            name: "Later".to_owned(),
        };
        let renamed = Command::Rename {
            row: RowId::from("locks"),
            name: "Later".to_owned(),
        };
        let space_renamed = Command::RenameProject {
            project: space.clone(),
            name: "Later".to_owned(),
        };
        let cases = [
            ("row home locks", "Rename", renamed),
            (
                "row home ideas",
                "New folder",
                folder(Some(RowId::from("ideas"))),
            ),
            ("space home", "New Folder", folder(None)),
            ("space home", "Rename", space_renamed),
            (
                "space home",
                "Delete Space…",
                Command::DeleteProject(space.clone()),
            ),
        ];
        for (id, title, wanted) in cases {
            pick(&mut screen, id, title);
            screen.say(GO, Some("Later"));
            assert_eq!(screen.shell.sent.borrow().last(), Some(&wanted), "{title}");
        }
    }

    const HOVERING: &str = r#"[
        {"id":"one.again","placement":"hover","on":"always","label":"Again"},
        {"id":"one.start","placement":"hover","on":"always","label":"Start"},
        {"id":"one.leave","placement":"hover","on":"always","label":"Leave","hold":true},
        {"id":"one.free","placement":"hover","on":"always","label":"Free",
         "confirm":{"title":"Free it?","body":"It is held","confirmLabel":"Free"}}
    ]"#;

    fn hovering(row: &mut Row) {
        row.actions = Action::read_all(HOVERING).unwrap_or_default();
    }

    fn failing(row: &mut Row) {
        let reason = "no".to_owned();
        row.operation = Some(Operation {
            label: row.label.clone(),
            phase: OperationPhase::Failed { reason },
            id: Some("op".into()),
            detail: None,
            dismissible: true,
        });
    }

    fn with_rows(
        cx: &mut TestAppContext,
        dress: fn(&mut Row),
    ) -> Screen<'_> {
        let mut screen = screen(cx);
        let mut rows = home();
        rows.iter_mut().for_each(dress);
        screen.shell.put("home", &rows);
        screen.refresh();
        screen
    }

    fn ran(action: &str) -> Command {
        Command::RunRowAction {
            row: RowId::from("locks"),
            extension: String::new(),
            action: action.to_owned(),
        }
    }

    #[gpui::test]
    fn what_hovers_on_a_desktop_runs_from_the_menu_or_asks_first(cx: &mut TestAppContext) {
        let mut screen = with_rows(cx, hovering);
        pick(&mut screen, "row home locks", "Again");
        pick(&mut screen, "row home locks", "Free");
        assert_eq!(screen.alert().title, "Free it?");
        assert_eq!(*screen.shell.sent.borrow(), [ran("one.again")]);
        screen.say(GO, None);
        assert_eq!(screen.shell.sent.borrow().last(), Some(&ran("one.free")));
    }

    #[gpui::test]
    fn what_hovers_on_a_desktop_leads_to_its_page_or_lets_the_row_leave(cx: &mut TestAppContext) {
        let mut screen = with_rows(cx, hovering);
        let draft = DraftThread {
            id: String::new(),
            space: "home".to_owned(),
            folder: "locks".to_owned(),
            parent: String::new(),
            mode: Mode::Import,
        };
        let opening = RowOpening::NewThread(draft.clone());
        screen.shell.opens.replace(opening);
        pick(&mut screen, "row home locks", "Start");
        let page = Event::Follow(Box::new(Outcome::OpenDraft(draft)));
        assert_eq!(screen.last(), Some(page));
        screen.shell.opens.replace(RowOpening::Held);
        pick(&mut screen, "row home locks", "Leave");
        screen.refresh();
        assert!(!screen.ids("row").contains(&"home locks".to_owned()));
        assert_eq!(*screen.shell.sent.borrow(), [], "it can still be kept");
    }

    #[gpui::test]
    fn a_failed_row_is_run_again_or_dismissed_from_its_menu(cx: &mut TestAppContext) {
        let mut screen = with_rows(cx, failing);
        let cases = [
            ("Retry", Command::RetryOperation("op".into())),
            ("Dismiss", Command::Dismiss(RowId::from("locks"))),
        ];
        for (title, command) in cases {
            pick(&mut screen, "row home locks", title);
            assert_eq!(screen.shell.sent.borrow().last(), Some(&command), "{title}");
        }
    }

    #[gpui::test]
    fn a_new_thread_starts_where_one_stands(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let last = |screen: &Screen<'_>| screen.told.borrow().last().cloned();
        screen.answer(&Answer::NewThread);
        let command = Command::NewThread(ProjectId::from("home"));
        assert_eq!(last(&screen), Some(Event::NewThread { command }));
        screen.press("row home crowbar");
        screen.answer(&Answer::NewThread);
        let command = Command::Thread(RowId::from("crowbar"));
        assert_eq!(last(&screen), Some(Event::NewThread { command }));
        assert_eq!(*screen.shell.sent.borrow(), []);
    }

    #[gpui::test]
    fn what_cannot_be_used_is_said_and_asked_for_again(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let cases = [("Rename", " ", "Later"), ("Change icon…", "too long", "🚀")];
        for (title, wrong, right) in cases {
            pick(&mut screen, "space home", title);
            let first = screen.alert();
            screen.say(GO, Some(wrong));
            let again = screen.alert();
            assert_eq!((&again.id, &again.title), (&first.id, &first.title));
            assert!(again.message.is_some(), "{title}");
            assert_eq!(again.field.map(|field| field.text).as_deref(), Some(wrong));
            let before = screen.shell.sent.borrow().len();
            screen.say(GO, Some(right));
            assert_eq!(screen.shell.sent.borrow().len(), before + 1, "{title}");
        }
    }
}
