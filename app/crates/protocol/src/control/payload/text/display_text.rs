use crate::error::{Error, Result};
use crate::identity::string_id::string_id;

const MAX_DISPLAY_TEXT_BYTES: usize = 1024;

fn validate(value: &str) -> Result<()> {
    if value.len() > MAX_DISPLAY_TEXT_BYTES {
        return Err(Error::too_long("display text", MAX_DISPLAY_TEXT_BYTES));
    }
    Ok(())
}

string_id!(DisplayText, validate);

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn is_capped_but_may_be_empty() {
        assert!(DisplayText::new("").is_ok(), "empty");
        assert!(
            DisplayText::new("x".repeat(MAX_DISPLAY_TEXT_BYTES)).is_ok(),
            "at the cap"
        );
        assert!(
            DisplayText::new("x".repeat(MAX_DISPLAY_TEXT_BYTES + 1)).is_err(),
            "over the cap"
        );
    }
}
