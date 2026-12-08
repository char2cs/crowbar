use gpui::MouseButton;
use serde::Deserialize;

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "lowercase")]
pub(crate) enum ClickButton {
    #[default]
    Left,
    Right,
}

impl ClickButton {
    pub(crate) fn mouse(self) -> MouseButton {
        match self {
            Self::Left => MouseButton::Left,
            Self::Right => MouseButton::Right,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn buttons_are_named_in_lowercase_and_default_to_the_primary_one() {
        let cases = [
            ("\"left\"", ClickButton::Left, MouseButton::Left),
            ("\"right\"", ClickButton::Right, MouseButton::Right),
        ];
        for (text, button, mouse) in cases {
            let parsed: ClickButton = serde_json::from_str(text).unwrap();
            assert_eq!((parsed, parsed.mouse()), (button, mouse), "{text}");
        }
        assert_eq!(ClickButton::default(), ClickButton::Left);
        assert!(serde_json::from_str::<ClickButton>("\"middle\"").is_err());
    }
}
