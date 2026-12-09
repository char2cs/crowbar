use crate::live::held::panel_state::expansions::Expansions;

#[derive(Debug, Clone, Default)]
pub(crate) struct Following {
    pub(crate) chat: Option<String>,
    pub(crate) expansions: Expansions,
    pub(crate) committing: bool,
    version: u64,
}

impl Following {
    pub(crate) fn version(&self) -> (u64, u64) {
        (self.version, self.expansions.version())
    }

    pub(super) fn follow(
        &mut self,
        chat: Option<String>,
    ) {
        self.version += 1;
        self.committing = false;
        self.chat = chat;
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn following_another_chat_moves_the_version_and_keeps_the_expansions() {
        let mut following = Following::default();
        let before = following.version();
        following.follow(Some("a".into()));
        assert_ne!(following.version(), before);
        let before = following.version();
        following.expansions.toggle("w", "src");
        assert_ne!(following.version(), before, "an expansion moves it");
        following.committing = true;
        following.follow(None);
        assert!(following.expansions.contains("w", "src"), "kept");
        assert!(!following.committing, "a commit belongs to the chat left");
    }
}
