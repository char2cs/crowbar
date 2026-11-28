use std::collections::BTreeMap;

use gradient::SpaceTheme;
use settings::{Error, Key, Read, Value, Write};
use tracing::warn;

const SPACE_THEMES: &str = "spaceThemes";
const LAST_SPACE: &str = "lastSpace";

/// The theme saved for `space`, or the default when none is readable.
pub fn space_theme(
    settings: &impl Read,
    space: &str,
) -> SpaceTheme {
    stored_themes(settings)
        .get(space)
        .map_or_else(SpaceTheme::default, |stored| parse_theme(space, stored))
}

/// The theme to show: the `active` space's, else the remembered space's.
pub fn shown_theme(
    settings: &impl Read,
    active: Option<&str>,
) -> SpaceTheme {
    let space = active
        .map(str::to_owned)
        .or_else(|| remembered_space(settings));
    space.map_or_else(SpaceTheme::default, |space| space_theme(settings, &space))
}

/// Saves `theme` as the theme of `space`, keeping the other spaces' themes.
///
/// # Errors
///
/// Returns [`Error::Rejected`] when the theme cannot be serialised, or the
/// settings backend refuses the write.
pub fn save_space_theme(
    settings: &(impl Read + Write),
    space: &str,
    theme: &SpaceTheme,
) -> Result<(), Error> {
    let text = serde_json::to_string(theme).map_err(|error| Error::Rejected {
        key: Key::from(SPACE_THEMES),
        reason: error.to_string(),
    })?;
    let mut themes = stored_themes(settings);
    themes.insert(space.to_owned(), text);
    settings.set(&Key::from(SPACE_THEMES), Value::Map(themes))
}

/// Remembers `space` as the last one shown, for the Starting screen. The
/// remembered space is not written again, so it signals no change.
///
/// # Errors
///
/// Returns the settings backend's error when the write is refused.
pub fn remember_space(
    settings: &(impl Read + Write),
    space: &str,
) -> Result<(), Error> {
    if remembered_space(settings).as_deref() == Some(space) {
        return Ok(());
    }
    settings.set(&Key::from(LAST_SPACE), Value::Text(space.to_owned()))
}

fn stored_themes(settings: &impl Read) -> BTreeMap<String, String> {
    match settings.get(&Key::from(SPACE_THEMES)) {
        None => BTreeMap::new(),
        Some(Value::Map(pairs)) => pairs,
        Some(_) => {
            warn!(
                key = SPACE_THEMES,
                "stored space themes are not a map; using defaults"
            );
            BTreeMap::new()
        },
    }
}

fn remembered_space(settings: &impl Read) -> Option<String> {
    settings
        .get(&Key::from(LAST_SPACE))
        .and_then(|value| value.as_text().map(str::to_owned))
}

fn parse_theme(
    space: &str,
    stored: &str,
) -> SpaceTheme {
    match serde_json::from_str::<SpaceTheme>(stored) {
        Ok(theme) => theme.sanitized(),
        Err(error) => {
            warn!(space, %error, "stored space theme is unreadable; using the default");
            SpaceTheme::default()
        },
    }
}

#[cfg(test)]
mod tests {
    use std::cell::{Cell, RefCell};
    use std::collections::BTreeMap;

    use gradient::{Point, SpaceTheme};
    use settings::{Key, Read, Snapshot, Value, Values, Write};

    use super::*;

    #[derive(Default)]
    struct Memory(RefCell<Values>, Cell<usize>);

    impl Read for Memory {
        fn snapshot(&self) -> Snapshot {
            Snapshot::new(self.0.borrow().clone())
        }

        fn get(
            &self,
            key: &Key,
        ) -> Option<Value> {
            self.0.borrow().get(key).cloned()
        }
    }

    impl Write for Memory {
        fn set(
            &self,
            key: &Key,
            value: Value,
        ) -> Result<(), Error> {
            self.1.set(self.1.get() + 1);
            self.0.borrow_mut().set(key.clone(), value);
            Ok(())
        }

        fn invoke(
            &self,
            id: &str,
        ) -> Result<(), Error> {
            Err(Error::Unavailable(format!(
                "memory settings have no `{id}`"
            )))
        }

        fn choose_engine_host(
            &self,
            id: &str,
        ) -> Result<(), Error> {
            Err(Error::Unavailable(format!(
                "memory settings follow no `{id}`"
            )))
        }
    }

    #[test]
    fn a_saved_theme_reads_back_equal_and_leaves_other_spaces_default() {
        let settings = Memory::default();
        let mut theme = SpaceTheme::default();
        theme.field_mut().place(Point::new(300.0, 171.0));
        theme.set_opacity(0.7);
        save_space_theme(&settings, "a", &theme).expect("saved");
        assert_eq!(space_theme(&settings, "a"), theme, "round trip");
        assert_eq!(space_theme(&settings, "b"), SpaceTheme::default(), "other");
    }

    #[test]
    fn shown_theme_follows_the_active_space_else_the_remembered_one() {
        let settings = Memory::default();
        let mut ember = SpaceTheme::default();
        ember.set_opacity(0.6);
        save_space_theme(&settings, "ember", &ember).expect("saved");
        remember_space(&settings, "ember").expect("remembered");
        assert_eq!(shown_theme(&settings, None), ember, "remembered");
        assert_eq!(
            shown_theme(&settings, Some("other")),
            SpaceTheme::default(),
            "active"
        );
        assert_eq!(
            shown_theme(&Memory::default(), None),
            SpaceTheme::default(),
            "nothing remembered"
        );
    }

    #[test]
    fn remembering_the_remembered_space_writes_nothing() {
        let settings = Memory::default();
        let writes = ["ember", "ember", "moss", "moss"].map(|space| {
            remember_space(&settings, space).expect("remembered");
            settings.1.get()
        });
        assert_eq!(writes, [1, 1, 2, 2]);
    }

    #[test]
    fn unreadable_stored_themes_read_as_default() {
        let cases = [
            (
                "garbled JSON",
                Value::Map(BTreeMap::from([("a".to_owned(), "{not json".to_owned())])),
            ),
            (
                "empty object",
                Value::Map(BTreeMap::from([("a".to_owned(), "{}".to_owned())])),
            ),
            ("not a map", Value::Text("a".to_owned())),
        ];
        for (name, stored) in cases {
            let settings = Memory::default();
            settings
                .set(&Key::from(SPACE_THEMES), stored)
                .expect("stored");
            assert_eq!(space_theme(&settings, "a"), SpaceTheme::default(), "{name}");
        }
    }

    #[test]
    fn stored_themes_come_back_sanitised() {
        let dot = r#"{"at":{"x":1.0,"y":2.0},"color":[1,2,3]}"#;
        let stored =
            format!(r#"{{"field":{{"dots":[{dot},{dot},{dot},{dot},{dot}]}},"opacity":9.0}}"#);
        let settings = Memory::default();
        settings
            .set(
                &Key::from(SPACE_THEMES),
                Value::Map(BTreeMap::from([("a".to_owned(), stored)])),
            )
            .expect("stored");
        let theme = space_theme(&settings, "a");
        assert_eq!(theme.field().dots().len(), 3, "{theme:?}");
        assert!((theme.opacity() - 0.8).abs() < 1e-9, "{theme:?}");
    }
}
