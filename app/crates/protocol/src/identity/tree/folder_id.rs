use crate::error::Result;
use crate::identity::string_id::{check_text, is_word_char, string_id};

fn validate(value: &str) -> Result<()> {
    check_text("folder id", value, is_word_char)
}

string_id!(FolderId, validate);

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn accepts_word_characters_only() {
        for ok in ["f1", "a-b_c.d:e"] {
            assert!(FolderId::new(ok).is_ok(), "{ok}");
        }
        for bad in ["", "a b", "a/b", "x".repeat(129).as_str()] {
            assert!(FolderId::new(bad).is_err(), "{bad:?}");
        }
    }
}
