use serde::{Deserialize, Serialize};

use crate::part::button::drawn::Drawn;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Symbol(String);

impl Symbol {
    #[must_use]
    pub fn of(icon: impl Drawn) -> Self {
        Self(icon.into())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::Drawing;

    #[test]
    fn a_symbol_is_written_as_the_name_of_its_drawing() {
        let written = serde_json::to_string(&Symbol::of(Drawing("Plus"))).unwrap();
        assert_eq!(written, r#""Plus""#);
    }
}
