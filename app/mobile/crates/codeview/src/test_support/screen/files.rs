use gpui::{Pixels, Point, point, px};
use sheet::{Answer, HeldRow};
use stage::Page;

use crate::test_support::screen::Screen;

impl Screen<'_> {
    pub(crate) fn files(&mut self) -> Vec<String> {
        let parts = self.parts();
        let rows = parts
            .iter()
            .filter_map(|part| part.id.strip_prefix("file "));
        rows.map(str::to_owned).collect()
    }

    pub(crate) fn scroll_files(
        &mut self,
        by: f32,
    ) {
        self.scroll(point(px(200.0), px(500.0)), (0.0, by));
    }

    pub(crate) fn tap_the_status_bar(
        &mut self,
        page: Page,
    ) {
        if page == Page::Files {
            let files = self
                .stand
                .read_with(self.cx, |stand, _| stand.files.clone());
            files.update_in(self.cx, |files, window, cx| files.scroll_to_top(window, cx));
            self.settle();
            return self.come_to_rest();
        }
        self.workspace
            .update(self.cx, |workspace, cx| workspace.scroll_to_top(page, cx));
        self.settle();
    }

    pub(crate) fn row_in_files(
        &mut self,
        at: Point<Pixels>,
    ) -> Option<HeldRow> {
        let files = self
            .stand
            .read_with(self.cx, |stand, _| stand.files.clone());
        files.read_with(self.cx, |files, cx| files.row_at(at, cx))
    }

    pub(crate) fn held_in_files(
        &mut self,
        id: &str,
    ) -> Option<HeldRow> {
        let at = self.middle_of(id);
        self.row_in_files(at)
    }

    pub(crate) fn offered_on(
        &mut self,
        id: &str,
    ) -> Vec<String> {
        let held = self.held_in_files(id).expect("a row can be held");
        let titled = held.groups.iter().map(|group| {
            let entries = group.entries.iter().map(|entry| entry.title.clone());
            entries.collect::<Vec<_>>()
        });
        titled.collect::<Vec<_>>().join(&"|".to_owned())
    }

    pub(crate) fn pick_on(
        &mut self,
        id: &str,
        title: &str,
    ) {
        let held = self.held_in_files(id).expect("a row can be held");
        let mut entries = held.groups.iter().flat_map(|group| &group.entries);
        let entry = entries.find(|entry| entry.title == title);
        let entry = entry.expect("it is offered").id.clone();
        self.answer(&Answer::PickEntry {
            menu: held.id,
            entry,
        });
    }
}
