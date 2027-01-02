use gpui::{Bounds, Context, Pixels, Point};
use sheet::{DropOperation, Phase, Request};
use sidebar::FileMove;

use crate::files_page::FilesPage;
use crate::files_page::carry::carried::Carried;
use crate::look::frame::frame_of;
use crate::workspace::file::offering::{ROOT, path_of};

impl FilesPage {
    pub fn carry(
        &mut self,
        row: &str,
        (at, phase): (Point<Pixels>, Phase),
        cx: &mut Context<'_, Self>,
    ) -> Option<Request> {
        let path = path_of(row)?;
        cx.notify();
        if phase == Phase::Began {
            self.lift((path, at), cx);
        }
        let Some(carried) = &mut self.carried else {
            return Some(self.back_to(path));
        };
        if phase == Phase::Cancelled {
            self.carried = None;
            return Some(self.back_to(path));
        }
        carried.at = at;
        self.aim(cx);
        let reply = self.proposal(path);
        if phase == Phase::Ended {
            self.put_down(cx);
        }
        Some(reply)
    }

    #[must_use]
    pub fn is_carrying(&self) -> bool {
        self.carried.is_some()
    }

    pub(crate) fn drop_a_stranger(
        &mut self,
        cx: &Context<'_, Self>,
    ) {
        let chat = self.workspace.read(cx).folder.files_chat();
        let carried = self.carried.take();
        self.carried = carried.filter(|carried| carried.is_from(chat.as_deref()));
    }

    fn lift(
        &mut self,
        (path, at): (&str, Point<Pixels>),
        cx: &Context<'_, Self>,
    ) {
        let workspace = self.workspace.read(cx);
        let kind = workspace.kind_of(path).filter(|_| path != ROOT.0);
        self.carried = kind.map(|kind| {
            let chat = workspace.folder.files_chat();
            Carried::new(FileMove::new(path, kind), chat, at)
        });
    }

    fn proposal(
        &self,
        path: &str,
    ) -> Request {
        let moving = self.carried.as_ref().filter(|it| it.command().is_some());
        let Some(target) = moving.and_then(Carried::target) else {
            return self.back_to(path);
        };
        let frame = self.frame_at(target.directory());
        Request::Drop {
            operation: DropOperation::Move,
            frame: frame.map(frame_of),
        }
    }

    fn back_to(
        &self,
        path: &str,
    ) -> Request {
        Request::Drop {
            operation: DropOperation::Cancel,
            frame: self.frame_at(path).map(frame_of),
        }
    }

    fn frame_at(
        &self,
        path: &str,
    ) -> Option<Bounds<Pixels>> {
        let frames = self.frames.borrow();
        let found = frames.iter().find(|(of, _, _)| of == path);
        found.map(|(_, _, frame)| *frame)
    }

    fn put_down(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let carried = self.carried.take();
        if let Some(command) = carried.and_then(|carried| carried.command()) {
            self.tell(cx, |workspace, cx| workspace.order(command, cx));
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::{DropOperation, Phase, Request};
    use sidebar::{Command, FileRow};

    use crate::test_support::folder::{file, folder};
    use crate::test_support::screen::Screen;

    const README: &str = "file README.md";
    const SRC: &str = "file src";
    const INSIDE: &str = "file src/lib.rs";
    const DOCS: &str = "file docs";
    const INNER: &str = "file docs/a.md";
    const HEADING: &str = "files heading";

    fn some() -> Vec<FileRow> {
        vec![
            folder("docs"),
            file("docs/a.md", sidebar::FileKind::File),
            folder("src"),
            file("src/lib.rs", sidebar::FileKind::File),
            file("README.md", sidebar::FileKind::File),
        ]
    }

    fn moved((path, new_path): Renamed) -> Command {
        Command::MoveFile {
            path: path.to_owned(),
            new_path: new_path.to_owned(),
        }
    }

    fn carried<'a>(
        cx: &'a mut TestAppContext,
        row: &str,
    ) -> Screen<'a> {
        let mut screen = Screen::with_files(cx, some());
        screen.turn_to_files();
        screen.carry_file(row, row, Phase::Began);
        screen
    }

    type Carry = (&'static str, &'static str, &'static str, Renamed);
    type Renamed = (&'static str, &'static str);

    const INTO_SRC: Renamed = ("README.md", "src/README.md");
    const TO_THE_ROOT: Renamed = ("docs/a.md", "a.md");
    const CARRIES: [Carry; 5] = [
        (README, SRC, SRC, INTO_SRC),
        (README, INSIDE, SRC, INTO_SRC),
        (SRC, DOCS, DOCS, ("src", "docs/src")),
        (INNER, README, HEADING, TO_THE_ROOT),
        (INNER, HEADING, HEADING, TO_THE_ROOT),
    ];

    fn flown(
        screen: &mut Screen<'_>,
        onto: &str,
        operation: DropOperation,
    ) -> Request {
        let frame = Some(screen.frame_of(onto));
        Request::Drop { operation, frame }
    }

    #[gpui::test]
    fn a_file_is_moved_where_it_is_let_go(cx: &mut TestAppContext) {
        for (row, onto, lands, renamed) in CARRIES {
            let mut screen = carried(cx, row);
            let there = flown(&mut screen, lands, DropOperation::Move);
            let over = screen.carry_file(row, onto, Phase::Moved);
            assert_eq!(over.as_ref(), Some(&there), "{row} over {onto}");
            assert_eq!(screen.carry_file(row, onto, Phase::Ended), Some(there));
            assert_eq!(screen.work.orders(), [moved(renamed)]);
            assert!(!screen.carries_a_file());
        }
    }

    #[gpui::test]
    fn a_file_let_go_where_it_was_flies_back(cx: &mut TestAppContext) {
        for (row, onto, last) in [
            (README, SRC, Phase::Cancelled),
            (README, README, Phase::Ended),
            (README, "filter", Phase::Ended),
            (SRC, INSIDE, Phase::Ended),
            (INSIDE, SRC, Phase::Ended),
        ] {
            let mut screen = carried(cx, row);
            let back = flown(&mut screen, row, DropOperation::Cancel);
            assert_eq!(screen.carry_file(row, onto, last), Some(back), "{onto}");
            assert_eq!(screen.work.orders(), []);
            assert!(!screen.carries_a_file());
        }
    }

    #[gpui::test]
    fn what_is_carried_stays_in_its_own_folder_s_thread(cx: &mut TestAppContext) {
        let mut screen = carried(cx, README);
        screen.work.folder.shows("t2");
        screen.change();
        screen.carry_file(README, SRC, Phase::Ended);
        assert_eq!(screen.work.orders(), []);
    }

    #[gpui::test]
    fn the_target_is_marked_while_a_file_is_over_it(cx: &mut TestAppContext) {
        for (onto, is_nest) in [(SRC, true), (HEADING, false)] {
            let mut screen = carried(cx, INNER);
            let before = screen.washes();
            screen.carry_file(INNER, onto, Phase::Moved);
            let (nest, root) = screen.washes();
            assert_eq!(before, (0, 0), "nothing is marked yet");
            assert_eq!((nest > 0, root > 0), (is_nest, !is_nest), "{onto}");
        }
    }
}
