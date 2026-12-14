use layout::Layout;
use protocol::PaneId;

use crate::panes::tracking::focused_chat::{chat_of_pane, chat_pane, focused_chat};

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct TabContext {
    pub(crate) chat: String,
    pub(crate) onto: PaneId,
}

pub(crate) fn tab_context(
    layout: &Layout,
    space: &str,
    from: &PaneId,
) -> Option<TabContext> {
    let chat = match layout.pane(from) {
        Some(_) => chat_of_pane(layout, from),
        None => focused_chat(layout, space),
    };
    thread_context(layout, chat?)
}

fn thread_context(
    layout: &Layout,
    chat: String,
) -> Option<TabContext> {
    let onto = chat_pane(layout, &chat)?;
    Some(TabContext { chat, onto })
}

#[cfg(test)]
mod tests {
    use protocol::{PaneTypeId, Params};

    use super::*;
    use crate::panes::kinds::pane_opener::open_view_commands;
    use crate::panes::kinds::serials::Serials;

    fn open(
        layout: &mut Layout,
        (type_id, key, value): (&str, &str, &str),
    ) {
        let serials = Serials::above(layout);
        let params = Params::default().with(key, value).unwrap();
        let view = (PaneTypeId::new(type_id).unwrap(), params);
        for command in open_view_commands(layout, "s", view, &serials).unwrap() {
            layout.apply(command).unwrap();
        }
    }

    fn context(
        layout: &Layout,
        from: &str,
    ) -> Option<(String, String)> {
        let found = tab_context(layout, "s", &PaneId::new(from).unwrap())?;
        Some((found.chat, found.onto.to_string()))
    }

    #[test]
    fn a_tab_is_opened_for_the_thread_of_the_chat_it_came_from() {
        let mut layout = Layout::default();
        open(&mut layout, ("core.chat", "threadId", "t1"));
        let expected = ("t1".to_owned(), "p1".to_owned());
        assert_eq!(context(&layout, "p1"), Some(expected));
    }

    #[test]
    fn a_page_outside_the_layout_acts_for_the_focused_chat() {
        let mut layout = Layout::default();
        open(&mut layout, ("core.chat", "threadId", "t1"));
        let found = context(&layout, "sidebar:git.changes");
        let expected = ("t1".to_owned(), "p1".to_owned());
        assert_eq!(found, Some(expected));
    }
}
