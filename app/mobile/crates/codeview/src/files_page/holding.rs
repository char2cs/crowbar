use gpui::{App, Pixels, Point};
use sheet::HeldRow;

use crate::files_page::FilesPage;
use crate::look::frame::frame_of;
use crate::workspace::file::offering::{ROOT, row_id};

const CORNER: f32 = 10.0;

impl FilesPage {
    #[must_use]
    pub fn row_at(
        &self,
        at: Point<Pixels>,
        cx: &App,
    ) -> Option<HeldRow> {
        let frames = self.frames.borrow();
        let mut under = frames.iter().filter(|(_, _, frame)| frame.contains(&at));
        let (path, kind, frame) = under.next()?;
        let workspace = self.workspace.read(cx);
        Some(HeldRow {
            id: row_id(path),
            frame: frame_of(*frame),
            corner: CORNER,
            groups: workspace.file_groups((path, *kind)),
            movable: path != ROOT.0 && !workspace.folder.files_locked(),
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::folder::many_files;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn the_row_under_the_finger_is_held_where_it_is_seen(cx: &mut TestAppContext) {
        let mut screen = Screen::with_files(cx, many_files(100));
        screen.turn_to_files();
        screen.scroll_files(-1_000.0);
        let first = screen.files()[2].clone();
        let id = format!("file {first}");
        let held = screen.held_in_files(&id).expect("a row can be held");
        assert_eq!((held.id.as_str(), held.movable), (id.as_str(), true));
        assert_eq!(held.frame, screen.frame_of(&id));
        assert!(
            screen.held_in_files("filter").is_none(),
            "the field stays a field"
        );
    }

    #[gpui::test]
    fn the_folder_itself_and_files_that_cannot_be_written_are_not_moved(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        let root = screen
            .held_in_files("files heading")
            .expect("it has a menu");
        assert!(!root.movable);
        drop(screen);
        let mut screen = Screen::with_locked_files(cx);
        screen.turn_to_files();
        let held = screen
            .held_in_files("file README.md")
            .expect("it has a menu");
        assert!(!held.movable);
    }

    #[gpui::test]
    fn a_panel_in_place_of_the_files_holds_no_row(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        screen.turn_to_files();
        let at = screen.middle_of("file src");
        assert!(screen.row_in_files(at).is_some());
        screen.press("section git.changes");
        assert!(screen.row_in_files(at).is_none());
    }
}
