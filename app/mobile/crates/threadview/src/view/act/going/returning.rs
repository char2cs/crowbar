use gpui::Context;
use sidebar::{ProjectId, RowId};

use crate::view::View;

impl View {
    #[must_use]
    pub fn path(&self) -> Option<(&ProjectId, &[RowId])> {
        let space = self.path_in.as_ref()?;
        Some((space, &self.path))
    }

    pub fn open_path(
        &mut self,
        (space, path): (ProjectId, Vec<RowId>),
        cx: &mut Context<'_, Self>,
    ) {
        (self.path_in, self.path) = (Some(space), path);
        self.refresh(cx);
    }

    pub(crate) fn is_path_elsewhere(&self) -> bool {
        let shown = self.shelf.active().map(|space| &space.id);
        let is_known = shown.is_some() || self.shelf.computer().is_read();
        !self.path.is_empty() && is_known && shown != self.path_in.as_ref()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{App, TestAppContext};
    use sidebar::ScopeSync;

    use super::*;
    use crate::test_support::rows::home;
    use crate::test_support::screen::Screen;
    use crate::view::event::Event;

    fn returned<'a>(
        cx: &'a mut TestAppContext,
        space: &str,
        folders: &[&str],
    ) -> Screen<'a> {
        let mut screen = Screen::at_home(cx);
        let spaces = screen.shell.spaces.take();
        screen.shell.sync.replace(ScopeSync::Pending);
        screen.refresh();
        let path = folders.iter().map(|id| RowId::from(*id)).collect();
        let space = ProjectId::from(space);
        screen
            .view
            .update(screen.cx, |view, cx| view.open_path((space, path), cx));
        screen.stand_at(2);
        assert_eq!(screen.last(), None, "nothing is read yet");
        screen.shell.spaces.replace(spaces);
        screen.shell.reads(ScopeSync::Pending, &[]);
        screen.refresh();
        assert_eq!(screen.ids("note"), Vec::<String>::new());
        screen.shell.sync.replace(ScopeSync::Ready);
        screen.shell.reads(ScopeSync::Ready, &home());
        screen.refresh();
        screen.follow_level();
        screen
    }

    #[gpui::test]
    fn the_folder_that_was_open_opens_again(cx: &mut TestAppContext) {
        let mut screen = returned(cx, "home", &["crowbar", "later"]);
        assert_eq!(screen.last(), None);
        assert_eq!(screen.element("title").label, "Later");
        assert_eq!(screen.ids("row"), ["home dark"]);
        screen.press("back");
        assert_eq!(screen.element("title").label, "crowbar");
        let path = |view: &View, _: &App| {
            let (space, path) = view.path()?;
            Some((space.clone(), path.to_vec()))
        };
        let path = screen.view.read_with(screen.cx, path);
        let whole = ["crowbar", "later"].map(RowId::from).to_vec();
        assert_eq!(path, Some((ProjectId::from("home"), whole)));
    }

    #[gpui::test]
    fn of_a_path_only_what_is_still_there_opens(cx: &mut TestAppContext) {
        let cases = [
            ("home", ["crowbar", "gone"], 1),
            ("work", ["crowbar", "later"], 0),
        ];
        for (space, folders, level) in cases {
            let screen = returned(cx, space, &folders);
            assert_eq!(screen.last(), Some(Event::OpenLevel { level }), "{space}");
        }
    }
}
