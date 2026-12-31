use gpui::{App, Context, Window};
use pagefeed::{Route, route_of_folder, route_of_thread};
use panehost::ExtensionView;
use protocol::ExtensionId;
use store::extensions::ViewTarget;

use crate::phone::route::row_kind::RowKind;
use crate::phone::route::thread::Thread;
use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(super) fn page_of_the_row(
        &self,
        row: &Thread,
        cx: &App,
    ) -> Route {
        if row.kind == RowKind::Folder {
            return self.page_of_the_folder(&row.id, cx);
        }
        let view = self.ports.pages.thread_view(&row.id);
        settled(route_of_thread(view, &row.id, |view| {
            self.declared(view, cx)
        }))
    }

    pub(crate) fn page_of_the_folder(
        &self,
        folder: &str,
        cx: &App,
    ) -> Route {
        let view = self.ports.pages.folder_view(folder);
        settled(route_of_folder(view, folder, |view| {
            self.declared(view, cx)
        }))
    }

    pub(crate) fn enter_folder(
        &mut self,
        folder: &str,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let space = self.ports.places.active_project();
        if let Some(space) = space {
            self.open_page((space.as_str(), folder), window, cx);
        }
    }

    fn declared(
        &self,
        view: &ViewTarget,
        cx: &App,
    ) -> Option<ExtensionView> {
        let extension = ExtensionId::new(&view.extension).ok()?;
        let desk = self.work.desk.read(cx);
        desk.declared_view(&extension, &view.view)
    }
}

fn settled(route: panehost::Result<Route>) -> Route {
    route.unwrap_or_else(|error| {
        tracing::warn!(%error, "the page of a row could not be built");
        Route::Refuse
    })
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use stage::Page;
    use ui::Readout;

    use super::*;
    use crate::phone::route;
    use crate::phone::shown::test_support::desk::BOARD;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const FOLDER: &str = "folder";
    const ROW: &str = "row inv folder";

    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Standing {
        On,
        Off,
    }

    fn with_a_page(
        opened: &mut Opened,
        standing: Standing,
    ) {
        opened.desk.viewed.set(Some(FOLDER));
        let view = ViewTarget {
            extension: "flows".to_owned(),
            name: "Flows".to_owned(),
            view: BOARD.to_owned(),
            on: standing == Standing::On,
        };
        let owned = (FOLDER.to_owned(), view);
        opened.web.view.replace(Some(owned));
        opened.change();
    }

    fn unopened(cx: &mut TestAppContext) -> Opened {
        open(cx, (route::Route::default(), px(402.0)))
    }

    #[gpui::test]
    fn a_row_with_its_own_page_opens_it_where_a_thread_would_stand(cx: &mut TestAppContext) {
        let mut opened = unopened(cx);
        with_a_page(&mut opened, Standing::On);
        opened.press_part("row inv demo");
        let name = opened.part_label(ROW);
        opened.press_part(ROW);
        assert_eq!(opened.standing().0, Page::Thread);
        let address = opened.web.address();
        assert!(address.contains("/panes/ext/flows/index.html"), "{address}");
        assert_eq!(opened.read(), None, "a folder is no thread to read");
        let title = opened.part_label("title-thread");
        assert!(name.contains(&title), "{name}: {title}");
        opened.press("open-code-thread");
        opened.settle();
        let parts = opened.window.update(Readout::of);
        let offers = |id: &str| parts.iter().any(|part| part.id == id);
        assert!(offers("title-code"));
        assert!(!offers("new-file"), "a folder has no files of its own");
    }

    #[gpui::test]
    fn while_the_extension_is_off_its_page_is_said_to_be_off(cx: &mut TestAppContext) {
        let mut opened = unopened(cx);
        with_a_page(&mut opened, Standing::Off);
        opened.press_part("row inv demo");
        opened.touch_part(ROW);
        assert_eq!(opened.standing().0, Page::Threads);
        let toasts = opened.ear.view.clone();
        let toasts = toasts.read_with(&opened.window, |view, _| view.toasts.clone());
        let said = toasts.read_with(&opened.window, |toasts, _| toasts.shown());
        assert_eq!(said.len(), 1);
        with_a_page(&mut opened, Standing::On);
        opened.send(store::Outcome::EnterFolder(FOLDER.to_owned()));
        opened.settle();
        assert_eq!(opened.standing().0, Page::Thread);
        let thread = opened.route().thread().cloned().expect("the row");
        assert_eq!((thread.id.as_str(), thread.kind), (FOLDER, RowKind::Folder));
    }
}
