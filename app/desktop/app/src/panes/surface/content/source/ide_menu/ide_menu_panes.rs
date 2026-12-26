use std::cell::RefCell;
use std::collections::BTreeSet;
use std::rc::Rc;

use keymap::Keymap;
use layout::{Layout, Tab};
use protocol::PaneId;

use crate::panes::surface::content::source::ide_menu::ide_menu_view::IdeMenuView;
use crate::shell::inbox::request::shell_request::ShellRequest;

pub(crate) struct IdeMenuPanes {
    chats: RefCell<BTreeSet<PaneId>>,
    keymap: RefCell<Rc<Keymap>>,
    requests: async_channel::Sender<ShellRequest>,
}

impl IdeMenuPanes {
    pub(crate) fn new(requests: async_channel::Sender<ShellRequest>) -> Self {
        Self {
            chats: RefCell::default(),
            keymap: RefCell::new(Rc::new(Keymap::defaults())),
            requests,
        }
    }

    pub(crate) fn follow(
        &self,
        layout: &Layout,
        keymap: &Keymap,
    ) {
        *self.chats.borrow_mut() = chats_showing_it(layout);
        *self.keymap.borrow_mut() = Rc::new(keymap.clone());
    }

    pub(crate) fn empty_editor(
        &self,
        chat: &PaneId,
    ) -> Option<IdeMenuView> {
        self.chats.borrow().contains(chat).then(|| IdeMenuView {
            chat: chat.clone(),
            keymap: Rc::clone(&self.keymap.borrow()),
            requests: self.requests.clone(),
        })
    }
}

fn chats_showing_it(layout: &Layout) -> BTreeSet<PaneId> {
    let shows = |tab: &Tab, pane: &PaneId| {
        let group = tab.group_of(pane);
        group.is_some_and(|group| group.chat() == Some(pane) && group.active_tab().is_none())
    };
    layout
        .tabs()
        .iter()
        .flat_map(|tab| tab.pane_ids().into_iter().filter(|pane| shows(tab, pane)))
        .collect()
}

#[cfg(test)]
mod tests {
    use layout::{Command, EditorView, PaneInstance, TabId};
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;

    fn open(
        layout: &mut Layout,
        (name, type_id): (&str, &str),
    ) {
        let instance = PaneInstance {
            pane_id: PaneId::new(name).unwrap(),
            type_id: PaneTypeId::new(type_id).unwrap(),
            params: Params::default().with("id", name).unwrap(),
            state: PaneState::default(),
        };
        let command = Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        };
        layout.apply(command).unwrap();
    }

    fn one_chat() -> Layout {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: layout::SpaceId::default(),
        };
        layout.apply(add).unwrap();
        open(&mut layout, ("c1", "core.chat"));
        layout
    }

    #[test]
    fn a_chat_has_the_menu_whenever_its_ide_has_no_tab_selected_open_or_not() {
        let panes = IdeMenuPanes::new(async_channel::unbounded().0);
        let chat = PaneId::new("c1").unwrap();
        let shown = |layout: &Layout| {
            panes.follow(layout, &Keymap::defaults());
            panes.empty_editor(&chat).is_some()
        };
        let mut layout = one_chat();
        assert!(shown(&layout), "a closed IDE draws it while it slides away");
        let pane = chat.clone();
        let view = EditorView::Open;
        layout.apply(Command::SetEditorView { pane, view }).unwrap();
        assert!(shown(&layout), "an open IDE with no tab");
        open(&mut layout, ("e1", "core.editor"));
        assert!(!shown(&layout), "a tab replaces the menu");
        let pane = chat.clone();
        layout.apply(Command::ShowIdeMenu { pane }).unwrap();
        assert!(shown(&layout), "asked for beside the tabs");
    }
}
