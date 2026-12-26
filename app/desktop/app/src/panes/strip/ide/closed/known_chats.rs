pub(crate) trait KnownChats {
    fn has_chat(
        &self,
        chat: &str,
    ) -> bool;
}

impl KnownChats for store::Store {
    fn has_chat(
        &self,
        chat: &str,
    ) -> bool {
        self.chat_row(chat).is_some()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::system::test_support::FakeSpace;

    #[test]
    fn a_chat_is_known_until_it_is_deleted() {
        let chats = FakeSpace::default();
        assert!(chats.has_chat("t1"));
        chats.delete("t1");
        assert!(!chats.has_chat("t1"));
    }
}
