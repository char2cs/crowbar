use codeview::Workspace;
use gpui::{App, Context, Edges, Hsla, Pixels, Point, Window, px, size};
use sheet::{Note, Request};
use ui::{Readout, ToastQueue};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::test_support::opened::Opened;

impl Opened {
    pub(crate) fn at_the_desk(
        &mut self,
        change: impl FnOnce(&mut Workspace, &mut Context<'_, Workspace>),
    ) {
        let desk = |view: &PhoneView, _: &App| view.work.desk.clone();
        let desk = self.ear.view.read_with(&self.window, desk);
        desk.update(&mut self.window, change);
        self.window.run_until_parked();
    }

    pub(crate) fn stand_on(
        &mut self,
        (width, height): (f32, f32),
        (left, right): (f32, f32),
    ) {
        self.sides.set(Edges {
            left: px(left),
            right: px(right),
            ..Edges::default()
        });
        self.window.simulate_resize(size(px(width), px(height)));
        self.settle();
        self.settle();
    }

    pub(crate) fn ends(&mut self) -> Vec<(String, f32, f32)> {
        let glass = self.glass().into_iter();
        let glass = glass.map(|one| (one.face.id, one.frame.x, one.frame.x + one.frame.width));
        let parts = self.window.update(Readout::of).into_iter().map(|part| {
            let ends = (part.frame.left().into(), part.frame.right().into());
            (part.id.to_string(), ends.0, ends.1)
        });
        parts.chain(glass).collect()
    }

    pub(crate) fn notes(&self) -> Vec<String> {
        let toasts = self
            .ear
            .view
            .read_with(&self.window, |view, _| view.toasts.clone());
        let shown = toasts.read_with(&self.window, |toasts, _| toasts.shown());
        shown.into_iter().map(|(_, note)| note).collect()
    }

    pub(crate) fn toast(
        &mut self,
        change: impl FnOnce(&mut ToastQueue, &mut Context<'_, ToastQueue>),
    ) {
        let toasts = |view: &PhoneView, _: &App| view.toasts.clone();
        let toasts = self.ear.view.read_with(&self.window, toasts);
        toasts.update(&mut self.window, change);
        self.settle();
    }

    pub(crate) fn said_notes(&self) -> Vec<Note> {
        let notes = self.spoken.last(|said| match said {
            Request::Notes { notes } => Some(notes.clone()),
            _ => None,
        });
        notes.unwrap_or_default()
    }

    pub(crate) fn button_top(&self) -> Option<f32> {
        let button = self.spoken.last(|said| match said {
            Request::NewThread { frame, .. } => Some(Some(frame.y)),
            Request::HideNewThread => Some(None),
            _ => None,
        });
        button.flatten()
    }

    pub(crate) fn tabs(&self) -> usize {
        let tabs = |view: &PhoneView, cx: &App| {
            let layout = view.work.desk.read(cx).layout();
            let panes = layout.pane_ids().filter_map(|pane| layout.pane(&pane));
            panes.filter(|pane| !pane.type_id.is_chat()).count()
        };
        self.ear.view.read_with(&self.window, tabs)
    }

    pub(crate) fn desk_dialog(&mut self) -> Option<protocol::PaneId> {
        let desk = |view: &PhoneView, cx: &App| view.work.desk.read(cx).dialog();
        self.ear.view.read_with(&self.window, desk)
    }

    pub(crate) fn swipe(
        &mut self,
        (x, y): (f32, f32),
    ) -> bool {
        let movement = format!(r#""movement":{{"x":{},"y":{}}}"#, x / 10.0, y / 10.0);
        let asked = format!(
            r#"{{"kind":"findSwipe","at":{{"x":200,"y":300}},{movement},"across":{{"before":0,"after":0}},"along":{{"before":0,"after":0}}}}"#
        );
        let begins = self.ear.asked(&asked) == Some(Request::Swipe { begins: true });
        for phase in ["began", "moved", "ended"] {
            self.tell(&format!(
                r#"{{"kind":"slide","at":{{"x":200,"y":300}},"travelled":{{"x":{x},"y":{y}}},"speed":{{"x":{x},"y":{y}}},"phase":"{phase}"}}"#
            ));
        }
        self.settle();
        begins
    }

    pub(crate) fn search(
        &mut self,
        words: &str,
    ) {
        assert!(self.swipe((0.0, 200.0)));
        self.window.simulate_input(words);
        self.settle();
    }

    pub(crate) fn open_the_found_thread(&mut self) {
        self.press_part("found inv child");
        self.settle();
    }

    pub(crate) fn page_ground(&mut self) -> Option<Hsla> {
        let last = |window: &mut Window, _: &mut App| {
            let whole = window.viewport_size().scale(window.scale_factor());
            let quads = window.painted_quads().into_iter().rev();
            let mut whole = quads.filter(|quad| quad.bounds.size == whole);
            whole.next()
        };
        self.window.update(last)?.background.as_solid()
    }

    pub(crate) fn layers_at(
        &mut self,
        at: Point<Pixels>,
    ) -> usize {
        let layers = |window: &mut Window, _: &mut App| {
            let at = at.scale(window.scale_factor());
            let quads = window.painted_quads().into_iter();
            quads.filter(|quad| quad.bounds.contains(&at)).count()
        };
        self.window.update(layers)
    }

    pub(crate) fn ground(&mut self) -> Option<Hsla> {
        let first = |window: &mut Window, _: &mut App| window.painted_quads().into_iter().next();
        self.window.update(first)?.background.as_solid()
    }
}
