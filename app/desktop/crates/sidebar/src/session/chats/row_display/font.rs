#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum Font {
    Heading,
    Mono,
    #[default]
    Text,
}

impl Font {
    pub fn parse(text: &str) -> Self {
        match text {
            "heading" => Self::Heading,
            "mono" => Self::Mono,
            _ => Self::default(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_style_font_parses_and_anything_else_is_text() {
        let cases = [
            ("heading", Font::Heading),
            ("mono", Font::Mono),
            ("text", Font::Text),
            ("", Font::Text),
            ("serif", Font::Text),
        ];
        for (text, expected) in cases {
            assert_eq!(Font::parse(text), expected, "{text}");
        }
    }
}
