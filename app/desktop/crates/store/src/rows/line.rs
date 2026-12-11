use slotview::{Item, Segment, Tone};

pub(crate) struct Line<'a> {
    pub(crate) text: &'a str,
    pub(crate) mono: bool,
}

impl Line<'_> {
    pub(crate) fn item(&self) -> Item {
        let segment = Segment {
            text: self.text.to_owned(),
            tone: Tone::Muted,
            mono: self.mono,
        };
        Item::Subtitle {
            segments: vec![segment],
            priority: 0,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_line_is_one_muted_subtitle_segment() {
        let item = Line {
            text: "feat",
            mono: true,
        }
        .item();
        let segment = Segment {
            text: "feat".into(),
            tone: Tone::Muted,
            mono: true,
        };
        let expected = Item::Subtitle {
            segments: vec![segment],
            priority: 0,
        };
        assert_eq!(item, expected);
    }
}
