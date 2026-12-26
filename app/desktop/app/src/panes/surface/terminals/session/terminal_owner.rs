use protocol::Params;
use ptysession::SessionPaths;

use crate::panes::surface::kinds::core::core_panes::THREAD_ID;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct TerminalOwner(String);

impl TerminalOwner {
    pub(super) fn of(params: &Params) -> Option<Self> {
        params.get(THREAD_ID).map(|chat| Self(chat.to_owned()))
    }

    pub(crate) fn chat(&self) -> &str {
        &self.0
    }

    pub(super) fn base(&self) -> ptysession::Result<SessionPaths> {
        SessionPaths::chat(&self.0)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const CASES: [(&str, &str, &str); 2] = [
        ("threadId", "c1", "/v1/threads/c1/terminals"),
        ("projectId", "p1", ""),
    ];

    #[test]
    fn only_a_chat_owns_a_terminal() {
        for (key, id, route) in CASES {
            let params = Params::default().with(key, id).unwrap();
            let base = TerminalOwner::of(&params).map(|owner| owner.base().unwrap());
            let path = base.as_ref().map_or("", SessionPaths::create_path);
            assert_eq!(path, route, "{key}");
        }
    }
}
