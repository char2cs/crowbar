use std::path::Path;

use gpui::{App, ClipboardItem, Image, ImageFormat};
use serde::Deserialize;

use crate::shell::ports::file::byte_source::ByteSource;
use crate::system::automation::drive::outcome::Outcome;
use crate::system::automation::input::clipboard::clipboard_error::ClipboardError;

const IMAGE_EXTENSIONS: [(&str, ImageFormat); 5] = [
    ("png", ImageFormat::Png),
    ("jpg", ImageFormat::Jpeg),
    ("jpeg", ImageFormat::Jpeg),
    ("webp", ImageFormat::Webp),
    ("gif", ImageFormat::Gif),
];

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
pub(crate) struct ClipboardSet {
    text: Option<String>,
    image: Option<String>,
}

impl ClipboardSet {
    pub(crate) fn write(
        &self,
        files: &dyn ByteSource,
        cx: &mut App,
    ) -> Outcome {
        self.item(files).map_or_else(Outcome::failed, |item| {
            cx.write_to_clipboard(item);
            Outcome::Done
        })
    }

    fn item(
        &self,
        files: &dyn ByteSource,
    ) -> Result<ClipboardItem, ClipboardError> {
        match (&self.text, &self.image) {
            (Some(text), None) => Ok(ClipboardItem::new_string(text.clone())),
            (None, Some(path)) => image_item(path, files),
            _ => Err(ClipboardError::NotOneSource),
        }
    }
}

fn image_item(
    path: &str,
    files: &dyn ByteSource,
) -> Result<ClipboardItem, ClipboardError> {
    let format = format_of(path).ok_or_else(|| ClipboardError::UnknownImage(path.to_owned()))?;
    let bytes = files
        .read_bytes(Path::new(path))
        .map_err(|source| ClipboardError::Unreadable {
            path: path.to_owned(),
            source,
        })?;
    Ok(ClipboardItem::new_image(&Image::from_bytes(format, bytes)))
}

fn format_of(path: &str) -> Option<ImageFormat> {
    let extension = Path::new(path).extension()?.to_str()?.to_lowercase();
    IMAGE_EXTENSIONS
        .iter()
        .find_map(|(known, format)| (*known == extension).then_some(*format))
}

#[cfg(test)]
mod tests {
    use std::io;

    use gpui::ClipboardEntry;

    use super::*;

    #[derive(Debug)]
    struct Files(Option<Vec<u8>>);

    impl ByteSource for Files {
        fn read_bytes(
            &self,
            _: &Path,
        ) -> io::Result<Vec<u8>> {
            self.0
                .clone()
                .ok_or_else(|| io::Error::from(io::ErrorKind::NotFound))
        }

        fn is_folder(
            &self,
            _: &Path,
        ) -> bool {
            false
        }

        fn remove_file(
            &self,
            _: &Path,
        ) -> io::Result<()> {
            Ok(())
        }
    }

    fn text(value: &str) -> ClipboardSet {
        ClipboardSet {
            text: Some(value.into()),
            image: None,
        }
    }

    fn image(path: &str) -> ClipboardSet {
        ClipboardSet {
            text: None,
            image: Some(path.into()),
        }
    }

    #[test]
    fn text_becomes_a_string_item() {
        let item = text("hello").item(&Files(None)).unwrap();
        assert_eq!(item.text().as_deref(), Some("hello"));
    }

    #[test]
    fn an_image_file_becomes_an_image_item_of_its_format() {
        let files = Files(Some(vec![1, 2, 3]));
        let item = image("/shots/a.PNG").item(&files).unwrap();
        let [ClipboardEntry::Image(held)] = item.entries() else {
            panic!("not one image: {item:?}");
        };
        assert_eq!(held.format, ImageFormat::Png);
        assert_eq!(held.bytes, [1_u8, 2, 3]);
    }

    #[test]
    fn sources_that_are_not_exactly_one_usable_thing_are_refused() {
        let both = ClipboardSet {
            text: Some("a".into()),
            image: Some("b.png".into()),
        };
        let neither = ClipboardSet {
            text: None,
            image: None,
        };
        let cases = [
            (both, "needs exactly one"),
            (neither, "needs exactly one"),
            (image("shot.bmp"), "not a png"),
            (image("/nowhere/shot.png"), "could not be read"),
        ];
        for (set, message) in cases {
            let error = set.item(&Files(None)).unwrap_err();
            assert!(error.to_string().contains(message), "{error}");
        }
    }
}
