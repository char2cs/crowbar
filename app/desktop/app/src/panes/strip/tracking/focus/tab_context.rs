use layout::{Layout, PaneInstance, Tab};
use panehost::Offer;
use protocol::PaneId;

use crate::panes::strip::tracking::focus::focused_chat::{chat_of_pane, chat_of_tab, chat_pane};
use crate::panes::surface::kinds::core::core_panes::{FOLDER_ID, THREAD_ID};
use crate::panes::surface::kinds::extension::extension_view::params::marks_view;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct TabContext {
    pub(crate) key: &'static str,
    pub(crate) value: String,
    pub(crate) offer: Offer,
    pub(crate) onto: PaneId,
}

pub(crate) fn tab_context(
    layout: &Layout,
    shown: Option<&Tab>,
    from: &PaneId,
) -> Option<TabContext> {
    let viewed = layout.pane(from).and_then(view_context);
    if viewed.is_some() {
        return viewed;
    }
    let chat = match layout.pane(from) {
        Some(_) => chat_of_pane(layout, from),
        None => shown.and_then(|tab| chat_of_tab(layout, tab)),
    };
    thread_context(layout, chat?)
}

fn thread_context(
    layout: &Layout,
    chat: String,
) -> Option<TabContext> {
    let onto = chat_pane(layout, &chat)?;
    Some(TabContext {
        key: THREAD_ID,
        value: chat,
        offer: Offer::Thread,
        onto,
    })
}

fn view_context(instance: &PaneInstance) -> Option<TabContext> {
    if !marks_view(&instance.params) {
        return None;
    }
    let (key, offer) = match instance.params.get(FOLDER_ID) {
        Some(_) => (FOLDER_ID, Offer::Folder),
        None => (THREAD_ID, Offer::Thread),
    };
    Some(TabContext {
        key,
        value: instance.params.get(key)?.to_owned(),
        offer,
        onto: instance.pane_id.clone(),
    })
}

#[cfg(test)]
mod tests {
    use protocol::{PaneTypeId, Params};

    use super::*;
    use crate::panes::surface::kinds::core::serials::Serials;
    use crate::panes::surface::kinds::host::pane_opener::open_view_commands;

    type Opened = (
        &'static str,
        &'static str,
        &'static str,
        Option<&'static str>,
    );
    type Found = (&'static str, String, Offer);
    type Case<'a> = (&'a str, &'a [Opened], &'a str, Option<Found>);

    fn viewed(
        params: Params,
        view: Option<&str>,
    ) -> Params {
        let Some(view) = view else {
            return params;
        };
        params
            .with("extension", "dw")
            .unwrap()
            .with("view", view)
            .unwrap()
    }

    fn open(
        layout: &mut Layout,
        opened: Opened,
    ) {
        let (type_id, key, value, view) = opened;
        let serials = Serials::above(layout);
        let params = Params::default().with(key, value).unwrap();
        let params = viewed(params, view);
        let view = (PaneTypeId::new(type_id).unwrap(), params);
        let commands = open_view_commands(layout, "s", view, &serials).unwrap();
        for command in commands {
            layout.apply(command).unwrap();
        }
    }

    fn context(
        layout: &Layout,
        from: &str,
    ) -> Option<Found> {
        let shown = layout.showing("s");
        let found = tab_context(layout, shown, &PaneId::new(from).unwrap())?;
        let key = found.key;
        Some((key, found.value, found.offer))
    }

    fn laid_out(panes: &[Opened]) -> Layout {
        let mut layout = Layout::default();
        for pane in panes {
            open(&mut layout, *pane);
        }
        layout
    }

    #[test]
    fn a_tab_is_opened_for_what_the_pane_it_came_from_shows() {
        const CHAT: Opened = ("core.chat", "threadId", "t1", None);
        const FOLDER_VIEW: Opened = ("core.folder", "folderId", "f1", Some("board"));
        const THREAD_VIEW: Opened = ("core.chat", "threadId", "t2", Some("run"));
        let cases: [Case<'_>; 4] = [
            (
                "a chat's thread",
                &[CHAT],
                "p1",
                Some(("threadId", "t1".to_owned(), Offer::Thread)),
            ),
            (
                "a page outside the layout acts for the shown tab's chat",
                &[CHAT],
                "sidebar:git.changes",
                Some(("threadId", "t1".to_owned(), Offer::Thread)),
            ),
            (
                "a folder view's folder",
                &[CHAT, FOLDER_VIEW],
                "p2",
                Some(("folderId", "f1".to_owned(), Offer::Folder)),
            ),
            (
                "a thread view's thread",
                &[CHAT, THREAD_VIEW],
                "p2",
                Some(("threadId", "t2".to_owned(), Offer::Thread)),
            ),
        ];
        for (name, panes, from, expected) in cases {
            assert_eq!(context(&laid_out(panes), from), expected, "{name}");
        }
    }
}
