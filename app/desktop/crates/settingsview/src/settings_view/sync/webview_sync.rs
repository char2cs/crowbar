use settings::Block;

use crate::screen::pages::records::extension_state::is_on;
use crate::settings_view::SettingsView;

impl SettingsView {
    pub(crate) fn sync_webview(&mut self) {
        let Some(host) = self.webviews.clone() else {
            return;
        };
        let wanted = self.wanted_webview();
        let wanted_extension = wanted.as_ref().map(|(extension, _)| extension);
        if wanted_extension == self.webview.as_ref() {
            return;
        }
        if let Some(open) = self.webview.take() {
            host.close(&open);
        }
        if let Some((extension, entry)) = wanted {
            host.open(&extension, &entry);
            self.webview = Some(extension);
        }
    }

    pub(crate) fn close_webview(&mut self) {
        let Some(host) = self.webviews.clone() else {
            return;
        };
        if let Some(open) = self.webview.take() {
            host.close(&open);
        }
    }

    fn wanted_webview(&self) -> Option<(String, String)> {
        let page = self.state.page()?;
        page.blocks().iter().find_map(|block| match block {
            Block::Webview(section) if is_on(self.records.as_ref(), section.extension()) => {
                Some((section.extension().to_owned(), section.entry().to_owned()))
            },
            _ => None,
        })
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{Bounds, Pixels, TestAppContext};
    use settings::{Record, RecordFlag};

    use crate::interaction::Intent;
    use crate::interaction::Runner as _;
    use crate::interaction::WebviewHost;
    use crate::screen::pages::records::test_support::{extension_backend, open_backed};

    #[derive(Default)]
    struct Journal(RefCell<Vec<String>>);

    impl WebviewHost for Journal {
        fn open(
            &self,
            extension: &str,
            entry: &str,
        ) {
            self.0
                .borrow_mut()
                .push(format!("open {extension} {entry}"));
        }

        fn place(
            &self,
            _: &str,
            _: Bounds<Pixels>,
        ) {
        }

        fn close(
            &self,
            extension: &str,
        ) {
            self.0.borrow_mut().push(format!("close {extension}"));
        }
    }

    fn page_extension() -> Record {
        Record::new("dw", "Workflows").flag(RecordFlag::new("enabled", "On").on())
    }

    #[gpui::test]
    fn the_webview_exists_while_its_page_is_open_and_goes_when_the_page_closes(
        cx: &mut TestAppContext
    ) {
        let journal = Rc::new(Journal::default());
        let host: Rc<dyn WebviewHost> = Rc::<Journal>::clone(&journal);
        let lists = vec![(settings::EXTENSION_RECORDS, vec![page_extension()])];
        let backend = extension_backend(lists);
        let (harness, cx) = open_backed(cx, "extension-dw", (backend, Some(host)));
        let view = harness.view;
        assert_eq!(
            *journal.0.borrow(),
            ["open dw ui/index.html#settings".to_owned()]
        );
        view.update_in(cx, |view, window, cx| {
            view.run(Intent::Select("extensions".into()), window, cx);
        });
        assert_eq!(
            journal.0.borrow().last().map(String::as_str),
            Some("close dw")
        );
        view.update_in(cx, |view, window, cx| {
            view.run(Intent::Select("extension-dw".into()), window, cx);
        });
        assert_eq!(journal.0.borrow().len(), 3);
        drop(view);
    }
}
