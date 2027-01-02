use serde::{Deserialize, Serialize};
use sha2::{Digest as _, Sha256};

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(transparent)]
pub struct SentTexts(Vec<String>);

impl SentTexts {
    pub fn add(
        &mut self,
        text: &str,
    ) {
        if !self.holds(text) {
            self.0.push(digest_of(text));
        }
    }

    #[must_use]
    pub fn holds(
        &self,
        text: &str,
    ) -> bool {
        !self.is_empty() && self.0.contains(&digest_of(text))
    }

    #[must_use]
    pub const fn is_empty(&self) -> bool {
        self.0.is_empty()
    }
}

fn digest_of(text: &str) -> String {
    format!("{:x}", Sha256::digest(text))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_text_that_was_sent_is_held_also_after_it_was_kept() {
        let mut sent = SentTexts::default();
        assert!(!sent.holds("a"));
        sent.add("a");
        sent.add("b");
        sent.add("a");
        let kept = serde_json::to_string(&sent).unwrap();
        let read: SentTexts = serde_json::from_str(&kept).unwrap();
        assert_eq!(read, sent);
        assert_eq!(read.0.len(), 2, "each once");
        let held = ["a", "b", "c", ""].map(|text| read.holds(text));
        assert_eq!(held, [true, true, false, false]);
    }
}
