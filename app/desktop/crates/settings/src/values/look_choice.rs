use crate::values::{Key, Read, Value};

const SIZE: &str = "uiFontSize";
const UI_FAMILY: &str = "uiFontFamily";
const HEADING_FAMILY: &str = "headingFontFamily";
const MONO_FAMILY: &str = "fontFamily";
const FAMILIES: [&str; 3] = [UI_FAMILY, HEADING_FAMILY, MONO_FAMILY];

#[derive(Debug, Clone, Default, PartialEq)]
pub struct LookChoice {
    pub mode: Option<String>,
    pub size: Option<f64>,
    pub families: [Option<String>; FAMILIES.len()],
}

impl LookChoice {
    pub const MODE: &str = "themeMode";
    pub const KEYS: [&str; 5] = [Self::MODE, SIZE, UI_FAMILY, HEADING_FAMILY, MONO_FAMILY];

    pub fn read(settings: &(impl Read + ?Sized)) -> Self {
        let stored = |key: &str| settings.get(&Key::from(key));
        let text = |key: &str| {
            stored(key)
                .as_ref()
                .and_then(Value::as_text)
                .map(str::to_owned)
        };
        Self {
            mode: text(Self::MODE),
            size: stored(SIZE).as_ref().and_then(Value::as_number),
            families: FAMILIES.map(text),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::FakeBackend;
    use crate::values::{Snapshot, Values};

    #[test]
    fn what_is_stored_is_read_and_the_rest_stays_open() {
        let stored = Values::default()
            .with("themeMode", "dark")
            .with("uiFontSize", 15.0)
            .with("fontFamily", "Menlo");
        let want = LookChoice {
            mode: Some("dark".to_owned()),
            size: Some(15.0),
            families: [None, None, Some("Menlo".to_owned())],
        };
        let read = |values| LookChoice::read(&FakeBackend::new(Snapshot::new(values)));
        assert_eq!(read(stored), want);
        assert_eq!(read(Values::default()), LookChoice::default());
    }
}
