use gpui::Context;
use sheet::{PickedFile, Request};
use store::FileError;

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::question::inquiry::Inquiry;

impl Workspace {
    pub(crate) fn change_upload(
        &mut self,
        added: Vec<PickedFile>,
        left_out: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((id, upload)) = self.questions.upload() else {
            return;
        };
        upload.files.extend(added);
        let paths = upload.leave_out(left_out);
        let (id, sheet) = (id.clone(), upload.sheet());
        cx.emit(Event::Ask(Box::new(Request::Change { id, sheet })));
        Self::drop_files(paths, cx);
    }

    pub(crate) fn upload(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let chosen = self.questions.upload();
        let Some(id) = chosen.map(|(id, _)| id.clone()) else {
            return;
        };
        let Some(Inquiry::Upload(upload)) = self.questions.take(&id) else {
            return;
        };
        cx.emit(Event::Ask(Box::new(Request::Close { id })));
        let (folder, paths) = (upload.folder.clone(), upload.paths());
        self.when_done(
            |work, done| work.upload_files(&folder, paths, Box::new(move |sent| done(Ok(sent)))),
            move |this, sent, cx| this.finish_upload(upload.picked(), sent, cx),
            cx,
        );
    }

    fn finish_upload(
        &mut self,
        picked: Vec<String>,
        sent: Result<Vec<String>, FileError>,
        cx: &mut Context<'_, Self>,
    ) {
        Self::drop_files(picked, cx);
        self.show_done(Some(sent), |_, _, _| {}, cx);
    }

    pub(crate) fn leave_question(
        &mut self,
        id: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(Inquiry::Upload(upload)) = self.questions.take(id) {
            Self::drop_files(upload.picked(), cx);
        }
    }

    fn drop_files(
        paths: Vec<String>,
        cx: &mut Context<'_, Self>,
    ) {
        if !paths.is_empty() {
            cx.emit(Event::Ask(Box::new(Request::DropFiles { paths })));
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn picked_files_are_uploaded_into_the_held_folder(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.pick_on("file src", "Upload File");
        assert_eq!(screen.files_to_upload(), [] as [String; 0]);
        screen.add_files(&["a.txt", "b.txt"]);
        screen.leave_out_file("a.txt");
        assert_eq!(screen.files_to_upload(), ["b.txt"]);
        screen.press_attach();
        assert_eq!(screen.work.uploads(), ["src < /tmp/b.txt"]);
        screen.press_attach();
        assert_eq!(screen.work.uploads().len(), 1, "it is sent once");
    }

    #[gpui::test]
    fn a_picked_file_is_dropped_once_nobody_reads_it_any_more(cx: &mut TestAppContext) {
        let leave: fn(&mut Screen<'_>) = |screen| screen.leave_out_file("a.txt");
        let send: fn(&mut Screen<'_>) = |screen| screen.press_attach();
        let close: fn(&mut Screen<'_>) = |screen| screen.close_the_upload();
        for (act, dropped) in [
            (leave, vec!["/tmp/a.txt"]),
            (send, vec!["/tmp/a.txt", "/tmp/b.txt"]),
            (close, vec!["/tmp/a.txt", "/tmp/b.txt"]),
        ] {
            let mut screen = Screen::open(cx);
            screen.turn_to_files();
            screen.pick_on("file src", "Upload File");
            screen.add_files(&["a.txt", "b.txt"]);
            assert_eq!(screen.dropped_files(), [] as [String; 0]);
            act(&mut screen);
            assert_eq!(screen.dropped_files(), dropped);
        }
    }
}
