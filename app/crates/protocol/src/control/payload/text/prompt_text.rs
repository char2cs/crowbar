use crate::error::{Error, Result};
use crate::identity::string_id::string_id;

const MAX_PROMPT_BYTES: usize = 64 * 1024;

fn validate(value: &str) -> Result<()> {
    if value.len() > MAX_PROMPT_BYTES {
        return Err(Error::too_long("prompt text", MAX_PROMPT_BYTES));
    }
    Ok(())
}

string_id!(PromptText, validate);

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn holds_a_long_prompt_with_lines_but_is_capped() {
        assert!(PromptText::new("").is_ok(), "empty");
        assert!(PromptText::new("a\nb".repeat(2000)).is_ok(), "a log");
        assert!(
            PromptText::new("x".repeat(MAX_PROMPT_BYTES)).is_ok(),
            "at the cap"
        );
        assert!(
            PromptText::new("x".repeat(MAX_PROMPT_BYTES + 1)).is_err(),
            "over the cap"
        );
    }
}
