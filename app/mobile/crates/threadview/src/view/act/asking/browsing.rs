use gpui::Context;
use sheet::{Request, Sheet};

use crate::ask::asked::Asked;
use crate::ask::browse::{Browse, FOLDERS};
use crate::ask::purpose::Purpose;
use crate::ask::step::Step;
use crate::view::View;

impl View {
    pub(crate) fn browse_for(
        &mut self,
        purpose: Purpose,
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self.shelf.computer().host().map(|host| host.id.clone());
        let asker = purpose.space().and_then(|space| self.shelf.host_of(space));
        let Some(host) = asker.or(shown) else {
            return;
        };
        self.browse = Some(Browse::new(purpose, host));
        self.read_folder();
        if let Some(sheet) = self.folder_sheet() {
            let id = FOLDERS.to_owned();
            Self::ask(Request::Show { id, sheet }, cx);
        }
    }

    pub(crate) fn show_folder(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(sheet) = self.folder_sheet() {
            let id = FOLDERS.to_owned();
            Self::ask(Request::Change { id, sheet }, cx);
        }
    }

    pub(crate) fn pick_place(
        &mut self,
        place: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let step = self.browse.as_mut().and_then(|browse| browse.pick(place));
        match step {
            None => {},
            Some(Step::Chosen) => self.name_chosen(cx),
            Some(Step::Moved | Step::Asked) => {
                self.read_folder();
                self.show_folder(cx);
            },
        }
    }

    fn name_chosen(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(browse) = self.browse.take() else {
            return;
        };
        let name = browse.folder_name().to_owned();
        let words = browse.purpose.clone();
        let asked = Asked::NameFor {
            purpose: browse.purpose,
            host: browse.host,
            folder: browse.path,
        };
        let alert = asked.named((words.title(), words.submit()), &name);
        let id = FOLDERS.to_owned();
        Self::ask(Request::Close { id }, cx);
        self.put((asked, alert), cx);
    }

    fn read_folder(&self) {
        if let Some(browse) = &self.browse {
            self.folders.ask(&browse.host, &browse.path);
        }
    }

    fn folder_sheet(&mut self) -> Option<Sheet> {
        let browse = self.browse.as_mut()?;
        browse.changed_sheet(&*self.folders)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Answer;
    use sidebar::{Command, HostId};

    use super::*;
    use crate::ask::asked::GO;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn a_new_space_is_made_from_a_folder_of_the_computer(cx: &mut TestAppContext) {
        let shell = Shell::new(vec![(project("here", "home"), Vec::new())]);
        shell.spaces.borrow_mut().clear();
        let mut screen = Screen::open(cx, shell);
        screen.disk.holds("/", &["work"]);
        screen.press("press new-space");
        assert!(matches!(screen.asked(), Some(Request::Show { .. })));
        screen.disk.holds("/work", &[]);
        for place in ["into /work", "here"].map(str::to_owned) {
            screen.answer(&Answer::PickPlace { place });
        }
        assert_eq!(*screen.disk.asked.borrow(), ["/", "/work"]);
        let text = screen.alert().field.map(|field| field.text);
        assert_eq!(text.as_deref(), Some("work"));
        screen.say(GO, text.as_deref());
        let made = Command::CreateSpace {
            name: "work".to_owned(),
            folder: "/work".to_owned(),
            host: HostId::from("here"),
        };
        assert_eq!(screen.shell.sent.borrow().last(), Some(&made));
    }
}
