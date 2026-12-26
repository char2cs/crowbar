#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum DecorationKind {
    Subtitle,
    Badge,
    Chip,
    Notice,
    Actions,
}

impl DecorationKind {
    pub fn parse(text: &str) -> Option<Self> {
        match text {
            "subtitle" => Some(Self::Subtitle),
            "badge" => Some(Self::Badge),
            "chip" => Some(Self::Chip),
            "notice" => Some(Self::Notice),
            "actions" => Some(Self::Actions),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_known_decoration_kind_parses_and_an_unknown_one_does_not() {
        let cases = [
            ("subtitle", Some(DecorationKind::Subtitle)),
            ("badge", Some(DecorationKind::Badge)),
            ("chip", Some(DecorationKind::Chip)),
            ("notice", Some(DecorationKind::Notice)),
            ("actions", Some(DecorationKind::Actions)),
            ("sparkle", None),
        ];
        for (text, expected) in cases {
            assert_eq!(DecorationKind::parse(text), expected, "{text}");
        }
    }
}
