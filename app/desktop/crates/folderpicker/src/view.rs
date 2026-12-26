mod actions;
pub(crate) mod look;
mod muted;
mod panels;
pub(crate) mod picker_event;
mod widgets;

use std::collections::BTreeSet;
use std::rc::Rc;
use std::sync::Arc;

use gpui::{Context, EventEmitter, IntoElement, ParentElement, Render, Styled, Window, div};
use store::{BrowseEntry, FolderBrowse, FolderListing, ROOT_PATH};
use ui::{Dialog, DialogSize, Surface, Theme};

use crate::folder_source::FolderSource;
use crate::folder_source::Reader;
use crate::folder_source::Requests;
use crate::view::look::{GAP, TITLE};
use crate::view::muted::muted;
use crate::view::picker_event::PickerEvent;

pub struct View {
    pub(crate) source: Rc<dyn FolderSource>,
    pub(crate) expanded: BTreeSet<String>,
    pub(crate) selected: Option<BrowseEntry>,
}

impl std::fmt::Debug for View {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("View")
            .field("selected", &self.selected)
            .finish_non_exhaustive()
    }
}

impl EventEmitter<PickerEvent> for View {}

impl Reader for Arc<FolderBrowse> {
    fn host_name(&self) -> String {
        FolderBrowse::host_name(self)
    }

    fn can_ask(&self) -> bool {
        FolderBrowse::can_ask(self)
    }

    fn listing(
        &self,
        path: &str,
    ) -> Option<FolderListing> {
        FolderBrowse::listing(self, path)
    }
}

impl Requests for Arc<FolderBrowse> {
    fn request(
        &self,
        path: &str,
    ) {
        FolderBrowse::request(self, path);
    }

    fn retry(
        &self,
        path: &str,
    ) {
        FolderBrowse::retry(self, path);
    }
}

impl View {
    #[cfg(feature = "automation")]
    pub fn field_values(&self) -> Vec<(&'static str, String)> {
        let path = self
            .selected
            .as_ref()
            .map_or("", |entry| entry.path.as_str());
        vec![("selected", path.to_owned())]
    }

    pub fn new(browse: Arc<FolderBrowse>) -> Self {
        Self::over(Rc::new(browse))
    }

    pub(crate) fn over(source: Rc<dyn FolderSource>) -> Self {
        Self {
            source,
            expanded: BTreeSet::new(),
            selected: None,
        }
    }

    pub(crate) fn ask_for_what_is_shown(&self) {
        self.source.request(ROOT_PATH);
        self.expanded
            .iter()
            .for_each(|path| self.source.request(path));
    }
}

impl Render for View {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.ask_for_what_is_shown();
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let host = self.source.host_name();
        let me = cx.entity();
        let body = div()
            .flex()
            .flex_col()
            .gap(GAP)
            .child(muted(&palette).child(format!("Browsing {host}'s filesystem")))
            .children(self.banner(&palette))
            .child(self.root(&palette, cx));
        Dialog::new("remote-folders")
            .title(TITLE)
            .size(DialogSize::Sm)
            .body(body)
            .footer(self.footer(cx))
            .on_close(move |_, cx| me.update(cx, |_, cx| Self::cancel(cx)))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::{Events, open, reachable_fake};

    #[gpui::test]
    fn rendering_asks_for_the_root_and_for_every_opened_folder(cx: &mut TestAppContext) {
        let (fake, events) = (reachable_fake(), Events::default());
        let (picker, cx) = open(cx, &fake, &events);
        cx.run_until_parked();
        picker.update(cx, |this, cx| {
            this.expanded.insert("/srv".to_owned());
            cx.notify();
        });
        cx.run_until_parked();
        let asked = fake.asked.borrow().clone();
        assert!(asked.contains(&"/".to_owned()), "the root is asked for");
        assert!(asked.contains(&"/srv".to_owned()), "the opened folder too");
    }
}
