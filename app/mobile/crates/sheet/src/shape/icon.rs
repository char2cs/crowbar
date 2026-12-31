use serde::{Deserialize, Serialize};

use crate::part::button::drawn::Drawn;
use crate::part::button::symbol::Symbol;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum Icon {
    Symbol { name: Symbol },
    Picture { data: String },
}

impl Icon {
    #[must_use]
    pub fn of(icon: impl Drawn) -> Self {
        let name = Symbol::of(icon);
        Self::Symbol { name }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::Drawing;

    #[test]
    fn an_icon_is_told_by_its_name() {
        let told = serde_json::to_string(&Icon::of(Drawing("Plus"))).unwrap();
        assert_eq!(told, r#"{"kind":"symbol","name":"Plus"}"#);
    }
}
