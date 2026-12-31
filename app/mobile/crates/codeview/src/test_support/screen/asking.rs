use protocol::PaneId;
use sheet::{Alert, Answer, Entry, Request, Shortcut};

use crate::test_support::screen::Screen;
use crate::workspace::part::event::Event;

impl Screen<'_> {
    pub(crate) fn alert(&self) -> Alert {
        let asked = self.asked(|request| match request {
            Request::Alert(alert) => Some(alert.clone()),
            _ => None,
        });
        asked.expect("something is asked")
    }

    pub(crate) fn answer_alert(
        &mut self,
        title: &str,
        text: Option<&str>,
    ) {
        let alert = self.alert();
        let button = alert.buttons.iter().find(|button| button.title == title);
        let button = button.expect("the button is there").id.clone();
        self.answer(&Answer::PressButton {
            alert: alert.id,
            button,
            text: text.map(str::to_owned),
        });
    }

    pub(crate) fn pick(
        &mut self,
        entry: &str,
    ) {
        let (menu, entries) = self.menu();
        assert!(entries.iter().any(|it| it.id == entry), "{entries:?}");
        self.answer(&Answer::PickEntry {
            menu,
            entry: entry.to_owned(),
        });
    }

    pub(crate) fn offered(&self) -> Vec<String> {
        let (_, entries) = self.menu();
        entries.into_iter().map(|entry| entry.id).collect()
    }

    pub(crate) fn looked_up(&self) -> Option<String> {
        self.asked(|request| match request {
            Request::LookUp { term } => Some(term.clone()),
            _ => None,
        })
    }

    pub(crate) fn shared(&self) -> Option<(String, sheet::Frame)> {
        self.asked(|request| match request {
            Request::Share { path, anchor } => Some((path.clone(), *anchor)),
            _ => None,
        })
    }

    pub(crate) fn menu_anchor(&self) -> sheet::Frame {
        let anchor = self.asked(|request| match request {
            Request::Menu { anchor, .. } => Some(*anchor),
            _ => None,
        });
        anchor.expect("a menu is asked for")
    }

    pub(crate) fn offered_keys(&self) -> Vec<String> {
        let keys = self.asked(|request| match request {
            Request::Keys { items } => Some(items.clone()),
            _ => None,
        });
        keys.into_iter().flatten().map(|key| key.id).collect()
    }

    pub(crate) fn is_control_held(&self) -> bool {
        let keys = self.asked(|request| match request {
            Request::Keys { items } => Some(items.clone()),
            _ => None,
        });
        let mut keys = keys.into_iter().flatten();
        keys.any(|key| key.id == "control" && key.role == sheet::Role::Main)
    }

    pub(crate) fn press_key(
        &mut self,
        id: &str,
    ) {
        self.answer(&Answer::Press { id: id.to_owned() });
    }

    pub(crate) fn dismiss_message(
        &mut self,
        key: &str,
    ) {
        self.workspace
            .update(self.cx, |workspace, _| workspace.message_dismissed(key));
    }

    pub(crate) fn shortcuts(&self) -> Vec<Shortcut> {
        self.workspace
            .read_with(self.cx, crate::workspace::Workspace::shortcuts)
    }

    pub(crate) fn return_to_the_app(&mut self) {
        self.answer(&Answer::Return);
    }

    pub(crate) fn press_shortcut(
        &mut self,
        id: &str,
    ) {
        self.answer(&Answer::Shortcut { id: id.to_owned() });
    }

    pub(crate) fn press_keys(
        &mut self,
        ids: &[&str],
    ) {
        for id in ids {
            self.press_key(id);
        }
    }

    pub(crate) fn acts(&self) -> Vec<(PaneId, String)> {
        let heard = self.told.borrow();
        let acts = heard.iter().filter_map(|event| match event {
            Event::Act { pane, action } => Some((pane.clone(), action.action.clone())),
            _ => None,
        });
        acts.collect()
    }

    pub(crate) fn link_opened(&self) -> Option<String> {
        let told = self.told.borrow();
        told.iter().rev().find_map(|event| match event {
            Event::OpenLink(url) => Some(url.clone()),
            _ => None,
        })
    }

    pub(crate) fn answer(
        &mut self,
        answer: &Answer,
    ) {
        let code = self.stand.read_with(self.cx, |stand, _| stand.code.clone());
        code.update_in(self.cx, |code, window, cx| code.answer(answer, window, cx));
        self.settle();
    }

    fn menu(&self) -> (String, Vec<Entry>) {
        let menu = self.asked(|request| match request {
            Request::Menu { id, groups, .. } => {
                let entries = groups.iter().flat_map(|group| group.entries.clone());
                Some((id.clone(), entries.collect()))
            },
            _ => None,
        });
        menu.expect("a menu is asked for")
    }

    pub(super) fn asked<T>(
        &self,
        of: impl Fn(&Request) -> Option<T>,
    ) -> Option<T> {
        let told = self.told.borrow();
        told.iter().rev().find_map(|event| match event {
            Event::Ask(request) => of(request),
            _ => None,
        })
    }
}
