use std::rc::Rc;

use gpui::{
    AppContext as _, Context, Entity, EventEmitter, IntoElement, Render, SharedString,
    Subscription, Window,
};
use ui::{Dialog, DialogSize, Surface, TextInput, TextInputEvent};

use crate::import_event::ImportEvent;
use crate::prompt::Prompt;
use crate::view::folder_text::{absolute, base_name};
use crate::view::look::{FOLDER_PLACEHOLDER, NAME_PLACEHOLDER};

mod folder_text;
mod look;
mod parts;

pub type Adding = Rc<dyn Fn(&str) -> bool>;

pub struct View {
    adding: Adding,
    title: SharedString,
    submit: SharedString,
    folder: Entity<TextInput>,
    name: Entity<TextInput>,
    _inputs: [Subscription; 2],
}

impl std::fmt::Debug for View {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter.debug_struct("View").finish_non_exhaustive()
    }
}

impl EventEmitter<ImportEvent> for View {}

impl View {
    #[cfg(feature = "automation")]
    pub fn field_values(
        &self,
        cx: &gpui::App,
    ) -> Vec<(&'static str, String)> {
        vec![
            ("folder", self.folder.read(cx).text().to_owned()),
            ("name", self.name.read(cx).text().to_owned()),
        ]
    }

    pub fn new(
        adding: Adding,
        prompt: Prompt,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let folder = cx.new(|cx| TextInput::new(FOLDER_PLACEHOLDER, cx).on(Surface::Window));
        let name = cx.new(|cx| TextInput::new(NAME_PLACEHOLDER, cx).on(Surface::Window));
        folder.update(cx, |field, cx| field.focus(window, cx));
        let inputs = [
            cx.subscribe(&folder, Self::on_input),
            cx.subscribe(&name, Self::on_input),
        ];
        Self {
            adding,
            title: prompt.title,
            submit: prompt.submit,
            folder,
            name,
            _inputs: inputs,
        }
    }

    pub fn set_folder(
        &mut self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.folder.update(cx, |field, cx| field.set_text(path, cx));
        if self.name.read(cx).text().is_empty() {
            let base = base_name(path).to_owned();
            self.name.update(cx, |field, cx| field.set_text(&base, cx));
        }
        cx.notify();
    }

    pub fn added(
        &mut self,
        folder: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if self.path(cx) == folder {
            cx.emit(ImportEvent::Close);
        }
    }

    fn on_input(
        &mut self,
        _: Entity<TextInput>,
        event: &TextInputEvent,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            TextInputEvent::Submitted => self.submit(cx),
            TextInputEvent::Cancelled => cx.emit(ImportEvent::Close),
            _ => cx.notify(),
        }
    }

    fn path(
        &self,
        cx: &Context<'_, Self>,
    ) -> String {
        self.folder.read(cx).text().trim().to_owned()
    }

    fn busy(
        &self,
        cx: &Context<'_, Self>,
    ) -> bool {
        (self.adding)(&self.path(cx))
    }

    fn submit(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let folder = self.path(cx);
        if !absolute(&folder) || self.busy(cx) {
            return;
        }
        let name = self.name.read(cx).text().trim().to_owned();
        cx.emit(ImportEvent::Add { folder, name });
    }
}

impl Render for View {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let me = cx.entity();
        Dialog::new("folder-import")
            .title(self.title.clone())
            .size(DialogSize::Md)
            .body(self.body(window, cx))
            .footer(self.footer(cx))
            .on_close(move |_, cx| me.update(cx, |_, cx| cx.emit(ImportEvent::Close)))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use gpui::{TestAppContext, VisualTestContext};

    use super::*;

    pub(super) type Heard = Rc<RefCell<Vec<ImportEvent>>>;

    pub(super) fn open<'a>(
        cx: &'a mut TestAppContext,
        busy: &'static str,
    ) -> (Entity<View>, Heard, &'a mut VisualTestContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let adding: Adding = Rc::new(move |folder| folder == busy);
        let (view, cx) = cx.add_window_view(|window, cx| {
            View::new(
                adding,
                Prompt::new("Add repository", "Add repository"),
                window,
                cx,
            )
        });
        let heard = Heard::default();
        let sink = record(Rc::clone(&heard));
        cx.update(|_, cx| cx.subscribe(&view, sink).detach());
        (view, heard, cx)
    }

    fn record(heard: Heard) -> impl FnMut(Entity<View>, &ImportEvent, &mut gpui::App) + 'static {
        move |_, event, _| heard.borrow_mut().push(event.clone())
    }

    fn type_into(
        view: &Entity<View>,
        (folder, name): (&str, &str),
        cx: &mut VisualTestContext,
    ) {
        view.update(cx, |view, cx| {
            view.folder
                .update(cx, |field, cx| field.set_text(folder, cx));
            view.name.update(cx, |field, cx| field.set_text(name, cx));
        });
    }

    #[gpui::test]
    fn only_an_absolute_folder_is_added_under_the_typed_name(cx: &mut TestAppContext) {
        let (view, heard, cx) = open(cx, "");
        type_into(&view, ("code/x", "X"), cx);
        view.update(cx, View::submit);
        assert!(heard.borrow().is_empty(), "a relative path is refused");
        type_into(&view, (" /srv/app ", " Web "), cx);
        view.update(cx, View::submit);
        let add = ImportEvent::Add {
            folder: "/srv/app".into(),
            name: "Web".into(),
        };
        assert_eq!(*heard.borrow(), [add]);
    }

    #[gpui::test]
    fn a_folder_being_added_is_not_asked_again_and_closes_once_added(cx: &mut TestAppContext) {
        let (view, heard, cx) = open(cx, "/srv/app");
        type_into(&view, ("/srv/app", ""), cx);
        view.update(cx, View::submit);
        assert!(heard.borrow().is_empty(), "Adding… is disabled");
        view.update(cx, |view, cx| view.added("/srv/other", cx));
        assert!(heard.borrow().is_empty(), "another folder's add");
        view.update(cx, |view, cx| view.added("/srv/app", cx));
        assert_eq!(*heard.borrow(), [ImportEvent::Close]);
    }

    fn browsed_name(
        typed: &str,
        cx: &mut TestAppContext,
    ) -> String {
        let (view, _, cx) = open(cx, "");
        type_into(&view, ("", typed), cx);
        view.update(cx, |view, cx| view.set_folder("/srv/app/", cx));
        view.read_with(cx, |view, cx| view.name.read(cx).text().to_owned())
    }

    #[gpui::test]
    fn a_browsed_folder_names_an_unnamed_import(cx: &mut TestAppContext) {
        assert_eq!(browsed_name("", cx), "app");
    }

    #[gpui::test]
    fn a_browsed_folder_keeps_a_typed_name(cx: &mut TestAppContext) {
        assert_eq!(browsed_name("Mine", cx), "Mine");
    }

    #[cfg(feature = "automation")]
    #[gpui::test]
    fn the_typed_folder_and_name_are_listed_as_fields(cx: &mut TestAppContext) {
        let (view, _, cx) = open(cx, "");
        type_into(&view, ("/work/app", "app"), cx);
        let fields = view.read_with(cx, View::field_values);
        assert_eq!(
            fields,
            [
                ("folder", "/work/app".to_owned()),
                ("name", "app".to_owned())
            ]
        );
    }
}
