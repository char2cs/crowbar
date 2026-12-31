use gpui::{App, Context, Window};
use pagefeed::{Route, route_of_folder, route_of_thread};
use panehost::ExtensionView;
use protocol::ExtensionId;
use store::extensions::ViewTarget;

use crate::phone::route::row_kind::RowKind;
use crate::phone::route::thread::Thread;
use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn page_of_the_row(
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

    pub(crate) fn what_is_off(
        &self,
        row: &Thread,
    ) -> Option<ViewTarget> {
        let pages = &self.ports.pages;
        let view = match row.kind {
            RowKind::Folder => pages.folder_view(&row.id),
            RowKind::Thread => pages.thread_view(&row.id),
        };
        view.filter(|view| !view.on)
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
    use gpui::TestAppContext;
    use stage::Page;
    use ui::Readout;

    use super::*;
    use crate::phone::shown::phone_view::work::page::own::test_support::{
        FOLDER, ROW, Standing, unopened, with_a_page,
    };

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
        assert_eq!(opened.notes().len(), 1);
        with_a_page(&mut opened, Standing::On);
        opened.send(store::Outcome::EnterFolder(FOLDER.to_owned()));
        opened.settle();
        assert_eq!(opened.standing().0, Page::Thread);
        let thread = opened.route().thread().cloned().expect("the row");
        assert_eq!((thread.id.as_str(), thread.kind), (FOLDER, RowKind::Folder));
    }
}
