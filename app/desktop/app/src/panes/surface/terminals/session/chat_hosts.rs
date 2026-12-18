use std::rc::Rc;

use crate::panes::surface::terminals::session::terminal_owner::TerminalOwner;

pub(crate) type HostOf = Rc<dyn Fn(&str) -> Option<String>>;

#[derive(Clone)]
pub(crate) struct ChatHosts {
    chat: HostOf,
    project: HostOf,
}

impl ChatHosts {
    pub(crate) fn new(
        chat: HostOf,
        project: HostOf,
    ) -> Self {
        Self { chat, project }
    }

    pub(crate) fn of(data: &Rc<store::Store>) -> Self {
        let (chats, projects) = (Rc::clone(data), Rc::clone(data));
        Self::new(
            Rc::new(move |chat| chats.chat_host(chat)),
            Rc::new(move |project| projects.project_host(project)),
        )
    }

    pub(crate) fn host(
        &self,
        owner: &TerminalOwner,
    ) -> Option<String> {
        (self.chat)(owner.chat())
    }

    pub(crate) fn project_host(
        &self,
        project: &str,
    ) -> Option<String> {
        (self.project)(project)
    }
}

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
