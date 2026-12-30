use std::rc::Rc;

use crate::panes::terminal_owner::TerminalOwner;

type HostOf = Rc<dyn Fn(&str) -> Option<String>>;

#[derive(Clone)]
pub struct ChatHosts {
    chat: HostOf,
    project: HostOf,
}

impl ChatHosts {
    pub fn new(
        chat: HostOf,
        project: HostOf,
    ) -> Self {
        Self { chat, project }
    }

    pub fn of(data: &Rc<store::Store>) -> Self {
        let (chats, projects) = (Rc::clone(data), Rc::clone(data));
        Self::new(
            Rc::new(move |chat| chats.chat_host(chat)),
            Rc::new(move |project| projects.project_host(project)),
        )
    }

    pub(super) fn host(
        &self,
        owner: &TerminalOwner,
    ) -> Option<String> {
        (self.chat)(owner.chat())
    }

    pub(super) fn project_host(
        &self,
        project: &str,
    ) -> Option<String> {
        (self.project)(project)
    }
}

ui::opaque_debug!(ChatHosts);

#[cfg(test)]
mod tests {
    use protocol::Params;

    use super::*;

    fn on_h2(id: &str) -> Option<String> {
        (id == "remote").then(|| "h2".to_owned())
    }

    fn owner(chat: &str) -> TerminalOwner {
        let params = Params::default().with("threadId", chat).unwrap();
        TerminalOwner::of(&params).unwrap()
    }

    #[test]
    fn a_terminal_runs_on_the_host_its_chat_lives_on() {
        let hosts = ChatHosts::new(Rc::new(on_h2), Rc::new(on_h2));
        let cases = [("remote", Some("h2")), ("local", None)];
        for (chat, expected) in cases {
            assert_eq!(hosts.host(&owner(chat)).as_deref(), expected, "{chat}");
            assert_eq!(hosts.project_host(chat).as_deref(), expected, "{chat}");
        }
    }
}
