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
            _ => {},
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
    use sidebar::{Command, ProjectId, RowId};

    use super::*;
    use crate::ask::asked::GO;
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
