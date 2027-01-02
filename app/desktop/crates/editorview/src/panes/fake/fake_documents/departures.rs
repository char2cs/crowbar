use crate::panes::fake::fake_documents::FakeDocuments;

impl FakeDocuments {
    pub fn loading(
        &self,
        chat: &str,
    ) {
        self.chats.borrow_mut().push(chat.to_owned());
    }

    pub fn unloading(
        &self,
        chat: &str,
    ) {
        self.chats.borrow_mut().retain(|known| known != chat);
    }

    pub fn knows(
        &self,
        chat: &str,
    ) -> bool {
        self.chats.borrow().iter().any(|known| known == chat)
    }

    pub fn depart(
        &self,
        chat: &str,
    ) {
        self.departed.borrow_mut().push(chat.to_owned());
    }

    pub fn bring_back(
        &self,
        chat: &str,
    ) {
        self.departed.borrow_mut().retain(|gone| gone != chat);
    }

    pub fn has_departed(
        &self,
        chat: &str,
    ) -> bool {
        self.departed.borrow().iter().any(|gone| gone == chat)
    }

    pub fn remove_workspace(
        &self,
        workspace: &str,
    ) {
        self.removed.borrow_mut().push(workspace.to_owned());
    }

    pub fn lists_workspace(
        &self,
        workspace: &str,
    ) -> bool {
        !self.removed.borrow().iter().any(|gone| gone == workspace)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_departed_chat_comes_back_and_a_removed_workspace_does_not() {
        let documents = FakeDocuments::default();
        documents.depart("c1");
        documents.remove_workspace("w1");
        assert!(documents.has_departed("c1"));
        assert!(!documents.lists_workspace("w1"));
        documents.bring_back("c1");
        assert!(!documents.has_departed("c1"));
        assert!(documents.lists_workspace("w2"));
    }
}
