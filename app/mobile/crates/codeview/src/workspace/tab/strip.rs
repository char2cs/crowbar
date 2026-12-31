use editorview::EditorTarget;
use gpui::{App, Context};
use ideshell::{TabLook, is_file, tab_look};
use layout::{Command, PaneGroup};
use protocol::PaneId;
use ui::{IconName, MaterialTable};

use crate::workspace::Workspace;
use crate::workspace::tab::bar_tab::BarTab;
use crate::workspace::tab::shown::Shown;

const NEW_TAB: &str = "New tab";

impl Workspace {
    pub(crate) fn group(&self) -> Option<&PaneGroup> {
        let chat = self.chat()?;
        self.layout().tab_of(&chat)?.group_of(&chat)
    }

    pub(crate) fn shown(&self) -> Shown {
        let group = self.group().filter(|group| !group.shows_ide_menu());
        let active = group.and_then(PaneGroup::active_tab);
        active.map_or(Shown::NewTab, |pane| Shown::Tab(pane.clone()))
    }

    #[must_use]
    pub fn shown_pane(&self) -> Option<PaneId> {
        match self.shown() {
            Shown::Tab(pane) => Some(pane),
            Shown::NewTab => None,
        }
    }

    #[must_use]
    pub fn is_shown_unsaved(&self) -> bool {
        let shown = self.shown_pane();
        shown.is_some_and(|pane| self.dirty.contains(&pane))
    }

    #[must_use]
    pub fn shown_path(&self) -> Option<String> {
        let shown = self.shown_pane()?;
        let target = EditorTarget::of(self.layout().pane(&shown)?)?;
        Some(target.file?.as_str().to_owned())
    }

    pub(crate) fn tabs(
        &self,
        cx: &mut App,
    ) -> Vec<BarTab> {
        let panes = self.group().map_or_default(PaneGroup::tabs);
        let open = panes.iter().filter_map(|pane| self.bar_tab(pane, cx));
        let open: Vec<_> = open.collect();
        let is_new = self.shown() == Shown::NewTab;
        open.into_iter().chain(is_new.then(new_tab)).collect()
    }

    fn bar_tab(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) -> Option<BarTab> {
        Some(BarTab {
            what: Shown::Tab(pane.clone()),
            look: self.look_of(pane, cx)?,
        })
    }

    pub(crate) fn select(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let pane = pane.clone();
        self.apply(vec![Command::FocusPane { pane }], cx);
    }

    pub(crate) fn name_of(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        let title = self.titles.get(pane).map(|title| title.to_string());
        let look = tab_look(self.layout().pane(pane)?, title.as_deref());
        Some(look.label.to_string())
    }

    fn look_of(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) -> Option<TabLook> {
        let instance = self.layout().pane(pane)?;
        let title = self.titles.get(pane).map(|title| title.to_string());
        let look = tab_look(instance, title.as_deref());
        let dirty = self.dirty.contains(pane);
        let look = TabLook { dirty, ..look };
        if !is_file(instance) {
            return Some(look);
        }
        let icons = self.folder.file_tree_view().icons;
        Some(look.pictured((icons, cx.default_global::<MaterialTable>())))
    }
}

fn new_tab() -> BarTab {
    let look = TabLook {
        icon: IconName::Plus,
        ..TabLook::plain(NEW_TAB)
    };
    BarTab {
        what: Shown::NewTab,
        look,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn ten_tabs_stand_in_their_order_and_the_one_in_the_middle_closes(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let names: Vec<_> = (0..10).map(|nth| format!("file-{nth}.rs")).collect();
        for name in &names {
            screen.open_file(name);
        }
        assert_eq!(screen.tabs(), names);
        assert_eq!(screen.selected().as_deref(), Some("file-9.rs"));
        screen.press("tab file-8.rs");
        assert_eq!(screen.selected().as_deref(), Some("file-8.rs"));
        screen.show_tab("file-4.rs");
        screen.come_to_rest();
        screen.press("close file-4.rs");
        let left: Vec<_> = names.iter().filter(|name| *name != "file-4.rs").collect();
        assert_eq!(screen.tabs().iter().collect::<Vec<_>>(), left);
        let beside = screen.selected();
        assert!(
            matches!(beside.as_deref(), Some("file-3.rs" | "file-5.rs")),
            "a neighbour is shown: {beside:?}"
        );
    }

    #[gpui::test]
    fn each_thread_has_tabs_of_its_own(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.show_thread("t2");
        assert_eq!(screen.tabs(), ["New tab"]);
        screen.open_file("b.rs");
        screen.show_thread("t1");
        assert_eq!(screen.tabs(), ["a.rs"]);
    }

    #[gpui::test]
    fn an_eleventh_file_takes_the_place_of_the_oldest_and_says_so(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for nth in 0..=10 {
            screen.open_file(&format!("file-{nth}.rs"));
        }
        assert_eq!(screen.tabs().first().map(String::as_str), Some("file-1.rs"));
        assert_eq!(screen.tabs().len(), 10);
        let said = screen.toasts();
        assert_eq!(
            said,
            ["Closed file-0.rs to stay within the open tab limit."]
        );
    }
}
