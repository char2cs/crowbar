use std::cell::RefCell;
use std::collections::BTreeMap;
use std::rc::Rc;

use gpui::{
    AnyElement, App, InteractiveElement as _, IntoElement, ParentElement, Styled, Window, div,
};
use layout::{Layout, Tab};
use protocol::PaneId;
use ui::{Surface, Theme, spacing, text_size};

use crate::panes::surface::editor::document::editor_panes::EditorPanes;
use crate::panes::surface::kinds::core::core_panes::{EDITOR, THREAD_ID};
use crate::panes::surface::kinds::extension::extension_view::params::marks_view;

const GONE: &str = "This thread is no longer here.";

const LINE_SELECTOR: &str = "gone-pane-line";

type Panes = BTreeMap<PaneId, (String, bool)>;

type Known = BTreeMap<String, Option<String>>;

pub(crate) struct GoneView {
    data: Option<Rc<store::Store>>,
    panes: RefCell<Panes>,
    known: RefCell<Known>,
}

impl GoneView {
    fn new(
        data: Option<Rc<store::Store>>,
        layout: &Layout,
    ) -> Self {
        let panes = panes_in(layout);
        let restored = panes.values().map(|(chat, _)| (chat.clone(), None));
        let view = Self {
            data,
            known: RefCell::new(restored.collect()),
            panes: RefCell::new(panes),
        };
        view.note_listed();
        view
    }

    pub(crate) fn of_store(
        data: &Rc<store::Store>,
        layout: &Layout,
    ) -> Self {
        Self::new(Some(Rc::clone(data)), layout)
    }

    pub(super) fn unwatched() -> Self {
        Self::new(None, &Layout::default())
    }

    pub(super) fn follow(
        &self,
        layout: &Layout,
    ) {
        *self.panes.borrow_mut() = panes_in(layout);
        self.note_listed();
    }

    pub(super) fn data_changed(
        &self,
        editors: &EditorPanes,
    ) {
        self.note_listed();
        let panes: Vec<PaneId> = self.panes.borrow().keys().cloned().collect();
        let waiting = panes
            .iter()
            .filter(|pane| editors.never_read(pane) && self.sentence(pane, editors).is_some());
        for pane in waiting {
            editors.show_kept_draft(pane);
        }
    }

    fn note_listed(&self) {
        let Some(data) = &self.data else {
            return;
        };
        let mut known = self.known.borrow_mut();
        let panes = self.panes.borrow();
        let listed = panes
            .values()
            .filter_map(|(chat, _)| Some((chat.clone(), Some(data.listed_space(chat)?))));
        known.extend(listed);
    }

    pub(crate) fn sentence(
        &self,
        pane: &PaneId,
        editors: &EditorPanes,
    ) -> Option<&'static str> {
        let panes = self.panes.borrow();
        let (chat, file) = panes.get(pane)?;
        let known = self.known.borrow();
        let space = known.get(chat)?;
        let loaded = *file && !editors.never_read(pane);
        let gone = self.data.as_ref()?.is_gone_chat(chat, space.as_deref());
        (!loaded && gone).then_some(GONE)
    }
}

pub(super) fn notice(
    sentence: &'static str,
    window: &Window,
    cx: &App,
) -> AnyElement {
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Window);
    let line = div()
        .max_w_full()
        .text_center()
        .text_size(text_size::SM)
        .text_color(palette.muted_foreground())
        .debug_selector(|| LINE_SELECTOR.into())
        .child(sentence);
    div()
        .size_full()
        .flex()
        .flex_col()
        .items_center()
        .justify_center()
        .p(spacing::STEP_3)
        .bg(palette.pane_background())
        .font_family(theme.ui_family())
        .child(line)
        .into_any_element()
}

fn panes_in(layout: &Layout) -> Panes {
    let panes = layout.tabs().iter().flat_map(Tab::pane_ids);
    panes
        .filter_map(|pane| {
            let held = layout.pane(&pane)?;
            let chat = held.params.get(THREAD_ID)?.to_owned();
            let file = holds_file(held)?;
            Some((pane.clone(), (chat, file)))
        })
        .collect()
}

fn holds_file(held: &layout::PaneInstance) -> Option<bool> {
    if marks_view(&held.params) {
        return None;
    }
    if held.type_id.is_chat() {
        return Some(false);
    }
    (held.type_id.as_str() == EDITOR).then_some(true)
}

ui::opaque_debug!(GoneView);

#[cfg(test)]
mod tests {
    use gpui::{Context, Render, TestAppContext, px, size};
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;

    struct Shown;

    impl Render for Shown {
        fn render(
            &mut self,
            window: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            notice(GONE, window, cx)
        }
    }

    #[gpui::test]
    fn the_sentence_stays_inside_a_narrow_pane(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let (_, window) = cx.add_window_view(|_, _| Shown);
        window.simulate_resize(size(px(240.0), px(300.0)));
        window.run_until_parked();
        let line = window.debug_bounds(LINE_SELECTOR).unwrap();
        assert!(
            line.left() >= px(0.0) && line.right() <= px(240.0),
            "{line:?}"
        );
    }

    #[test]
    fn only_a_chat_and_a_file_pane_have_something_to_say() {
        let pane = |kind: &str| layout::PaneInstance {
            pane_id: PaneId::new("p").unwrap(),
            type_id: PaneTypeId::new(kind).unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        };
        let cases = [
            ("core.chat", Some(false)),
            (EDITOR, Some(true)),
            ("core.terminal", None),
            ("core.settings", None),
        ];
        for (kind, expected) in cases {
            assert_eq!(holds_file(&pane(kind)), expected, "{kind}");
        }
    }
}
