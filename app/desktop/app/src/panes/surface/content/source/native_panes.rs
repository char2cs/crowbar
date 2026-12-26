use gpui::{AnyElement, App, IntoElement as _, Window, div};
use keymap::Keymap;
use layout::ScrollFacts;
use protocol::PaneId;

use crate::panes::surface::content::setting::settings_panes::SettingsPanes;
use crate::panes::surface::content::source::disabled_view::DisabledView;
use crate::panes::surface::content::source::gone_view::{self, GoneView};
use crate::panes::surface::content::source::ide_menu::ide_menu_panes::IdeMenuPanes;
use crate::panes::surface::editor::document::editor_panes::EditorPanes;
use crate::panes::surface::terminals::session::terminal_panes::TerminalPanes;

pub(crate) struct NativePanes {
    terminals: TerminalPanes,
    ide_menus: IdeMenuPanes,
    editors: EditorPanes,
    settings: SettingsPanes,
    disabled: DisabledView,
    pub(crate) gone: GoneView,
}

impl NativePanes {
    pub(crate) fn new(
        terminals: TerminalPanes,
        ide_menus: IdeMenuPanes,
        editors: EditorPanes,
        settings: SettingsPanes,
    ) -> Self {
        Self {
            terminals,
            ide_menus,
            editors,
            settings,
            disabled: DisabledView::unwatched(),
            gone: GoneView::unwatched(),
        }
    }

    pub(crate) fn noticing(
        mut self,
        disabled: DisabledView,
        gone: GoneView,
    ) -> Self {
        self.disabled = disabled;
        self.gone = gone;
        self
    }

    pub(crate) fn settings(&self) -> &SettingsPanes {
        &self.settings
    }

    pub(crate) fn editors(&self) -> &EditorPanes {
        &self.editors
    }

    pub(crate) fn follow(
        &self,
        (layout, focused): (&layout::Layout, Option<&PaneId>),
        keymap: &Keymap,
    ) {
        self.terminals.release();
        self.ide_menus.follow(layout, keymap);
        self.editors.follow(layout, focused);
        self.settings.follow(layout, focused);
        self.disabled.follow(layout);
        self.gone.follow(layout);
    }

    pub(crate) fn data_changed(
        &self,
        cx: &mut App,
    ) {
        self.editors.data_changed(cx);
        self.terminals.data_changed();
        self.gone.data_changed(&self.editors);
    }

    pub(crate) fn terminals(&self) -> &TerminalPanes {
        &self.terminals
    }

    pub(crate) fn focus(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) {
        self.terminals.focus(pane, window, cx);
        self.editors.focus(pane, window, cx);
        self.settings.focus(pane, window, cx);
    }

    pub(crate) fn is_native(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.terminals.is_terminal(pane)
            || self.editors.draws(pane)
            || self.settings.contains(pane)
            || self.disabled.is_off(pane)
            || self.gone.sentence(pane, &self.editors).is_some()
    }

    pub(super) fn empty_editor(
        &self,
        chat: &PaneId,
    ) -> AnyElement {
        match self.ide_menus.empty_editor(chat) {
            Some(menu) => menu.into_any_element(),
            None => div().into_any_element(),
        }
    }

    pub(crate) fn scroll_facts(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> ScrollFacts {
        if let Some(facts) = self.terminals.scroll_facts(pane, cx) {
            return facts;
        }
        if self.editors.draws(pane) {
            return self.editors.scroll_facts(pane, cx);
        }
        ScrollFacts::KEEPS
    }

    pub(super) fn content(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) -> AnyElement {
        if let Some(sentence) = self.gone.sentence(pane, &self.editors) {
            return gone_view::notice(sentence, window, cx);
        }
        if let Some(editor) = self.editors.content(pane, window, cx) {
            return editor;
        }
        if let Some(view) = self.settings.view(pane, window, cx) {
            return view.into_any_element();
        }
        if let Some(view) = self.disabled.view(pane, window, cx) {
            return view;
        }
        match self.terminals.view(pane, cx) {
            Some(view) => view.into_any_element(),
            None => div().into_any_element(),
        }
    }
}

ui::opaque_debug!(NativePanes);

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::panes::surface::terminals::session::terminal_ids::TerminalIds;
    use crate::system::test_support::idle_terminals;

    fn native() -> NativePanes {
        NativePanes::new(
            idle_terminals(TerminalIds::default()),
            IdeMenuPanes::new(async_channel::unbounded().0),
            crate::system::test_support::idle_editors(),
            crate::system::test_support::idle_settings(),
        )
    }

    #[gpui::test]
    fn following_a_layout_without_a_terminal_drops_its_view(cx: &mut TestAppContext) {
        cx.executor().allow_parking();
        cx.update(|cx| ui::init(cx).unwrap());
        let ids = TerminalIds::default();
        ids.follow(&crate::system::test_support::terminal_layout(Some("c1")));
        let native = NativePanes::new(
            idle_terminals(ids.clone()),
            IdeMenuPanes::new(async_channel::unbounded().0),
            crate::system::test_support::idle_editors(),
            crate::system::test_support::idle_settings(),
        );
        let (_root, cx) = cx.add_window_view(|_, _| gpui::Empty);
        let pane = PaneId::new("t1").unwrap();
        let view = cx.update(|_, cx| native.terminals.view(&pane, cx));
        let view = view.expect("a terminal").downgrade();
        let gone = layout::Layout::default();
        ids.follow(&gone);
        native.follow((&gone, None), &Keymap::defaults());
        cx.run_until_parked();
        assert!(
            view.upgrade().is_none(),
            "released without being asked again"
        );
    }

    #[gpui::test]
    fn a_pane_nobody_registered_is_a_web_pane_that_keeps_its_swipes(cx: &mut TestAppContext) {
        let pane = PaneId::new("p1").unwrap();
        let native = native();
        assert!(!native.is_native(&pane), "unknown pane");
        let facts = cx.update(|cx| native.scroll_facts(&pane, cx));
        assert_eq!(facts, ScrollFacts::KEEPS);
    }
}
