use std::rc::Rc;

use crate::panes::terminals::terminal_owner::TerminalOwner;

pub(crate) type HostOf = Rc<dyn Fn(&str) -> Option<String>>;

#[derive(Clone)]
pub(crate) struct ChatHosts {
    chat: HostOf,
}

impl ChatHosts {
    pub(crate) fn new(chat: HostOf) -> Self {
        Self { chat }
    }

    pub(crate) fn of(data: &Rc<store::Store>) -> Self {
        let chats = Rc::clone(data);
        Self::new(Rc::new(move |chat| chats.chat_host(chat)))
    }

    pub(crate) fn host(
        &self,
        owner: &TerminalOwner,
    ) -> Option<String> {
        (self.chat)(owner.chat())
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
        let hosts = ChatHosts::new(Rc::new(on_h2));
        let cases = [("remote", Some("h2")), ("local", None)];
        for (chat, expected) in cases {
            assert_eq!(hosts.host(&owner(chat)).as_deref(), expected, "{chat}");
        }
    }
}
