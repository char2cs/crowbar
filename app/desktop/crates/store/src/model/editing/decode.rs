use std::string::FromUtf8Error;

use base64::Engine as _;

use crate::model::editing::not_utf8::NotUtf8;
use crate::model::live::DocumentBody;

const BASE64: &str = "base64";

pub(crate) fn text(body: &DocumentBody) -> Result<String, NotUtf8> {
    if body.encoding != BASE64 {
        return Ok(body.content.clone());
    }
    let Ok(bytes) = base64::engine::general_purpose::STANDARD.decode(&body.content) else {
        return Err(unread(body.content.clone()));
    };
    String::from_utf8(bytes).map_err(latin_1)
}

fn latin_1(error: FromUtf8Error) -> NotUtf8 {
    unread(error.into_bytes().into_iter().map(char::from).collect())
}

const fn unread(shown: String) -> NotUtf8 {
    NotUtf8 { shown }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn read(
        content: &str,
        encoding: &str,
    ) -> Result<String, String> {
        let body = DocumentBody {
            version: None,
            content: content.into(),
            encoding: encoding.into(),
        };
        text(&body).map_err(|unread| unread.shown)
    }

    #[test]
    fn only_bytes_that_are_utf_8_are_text_and_the_others_are_shown_as_latin_1() {
        let cases = [
            ("héllo", "", Ok("héllo")),
            ("aMOp", BASE64, Ok("hé")),
            ("AP9B", BASE64, Err("\u{0}\u{ff}A")),
            ("%%", BASE64, Err("%%")),
        ];
        for (content, encoding, expected) in cases {
            let read = read(content, encoding);
            let expected = expected.map(str::to_owned).map_err(str::to_owned);
            assert_eq!(read, expected, "{content}");
        }
    }
}
