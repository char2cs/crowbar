use std::iter::successors;

use serde::{Deserialize, Serialize};

use crate::control::call::request_id::RequestId;
use crate::protocol::MAX_FRAME_BYTES;

const ENVELOPE_BYTES: usize = 256;
const MOST_BYTES_PER_ESCAPED_BYTE: usize = 2;
const MAX_TEXT_BYTES: usize = (MAX_FRAME_BYTES - ENVELOPE_BYTES) / MOST_BYTES_PER_ESCAPED_BYTE;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct ResponsePart {
    id: RequestId,
    text: String,
    last: bool,
}

impl ResponsePart {
    #[must_use]
    pub fn text(&self) -> &str {
        &self.text
    }

    pub(crate) fn split(
        id: RequestId,
        text: &str,
    ) -> Vec<Self> {
        successors(Some(cut(text)), |(_, rest)| {
            (!rest.is_empty()).then(|| cut(rest))
        })
        .map(|(head, rest)| Self {
            id,
            text: head.to_owned(),
            last: rest.is_empty(),
        })
        .collect()
    }
}

fn cut(text: &str) -> (&str, &str) {
    text.split_at(text.floor_char_boundary(MAX_TEXT_BYTES))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::control::ShellFrame;
    use crate::protocol::encode;

    fn fits_a_frame(part: ResponsePart) -> bool {
        encode(&ShellFrame::ResponsePart(part)).is_ok()
    }

    #[test]
    fn every_part_fits_a_frame_and_together_they_are_the_text() {
        let cases = [
            ("nothing", String::new(), 1),
            ("one full part", "a".repeat(MAX_TEXT_BYTES), 1),
            ("one byte more", "a".repeat(MAX_TEXT_BYTES + 1), 2),
            ("only quotes", "\"".repeat(MAX_TEXT_BYTES * 2), 2),
            (
                "wide letters",
                format!("a{}", "é".repeat(MAX_TEXT_BYTES)),
                3,
            ),
        ];
        for (name, text, count) in cases {
            let parts = ResponsePart::split(RequestId::new(u64::MAX), &text);
            let whole: String = parts.iter().map(ResponsePart::text).collect();
            let last = parts.iter().position(|part| part.last);
            assert_eq!((parts.len(), last), (count, Some(count - 1)), "{name}");
            assert!(whole == text, "{name}: every byte arrives in order");
            assert!(parts.into_iter().all(fits_a_frame), "{name}");
        }
    }
}
