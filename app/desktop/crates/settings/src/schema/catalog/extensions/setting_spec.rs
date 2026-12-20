use crate::schema::Row;
use crate::schema::catalog::extensions::setting_kind::SettingKind;
use crate::values::Value;

const THIS_SPACE: &str = "this Space";

#[derive(Debug, Clone, PartialEq)]
pub struct SettingSpec {
    pub(super) key: String,
    pub(super) section: String,
    pub(super) title: String,
    pub(super) description: String,
    pub(super) kind: SettingKind,
    pub(super) default: Value,
    pub(super) space_scoped: bool,
}

impl SettingSpec {
    pub fn new(
        key: impl Into<String>,
        title: impl Into<String>,
        kind: SettingKind,
        default: Value,
    ) -> Self {
        Self {
            key: key.into(),
            section: String::new(),
            title: title.into(),
            description: String::new(),
            kind,
            default,
            space_scoped: false,
        }
    }

    #[must_use]
    pub fn in_section(
        mut self,
        section: impl Into<String>,
    ) -> Self {
        self.section = section.into();
        self
    }

    #[must_use]
    pub fn described(
        mut self,
        description: impl Into<String>,
    ) -> Self {
        self.description = description.into();
        self
    }

    #[must_use]
    pub fn per_space(mut self) -> Self {
        self.space_scoped = true;
        self
    }

    pub(super) fn row(&self) -> Row {
        Row::new(self.key.as_str(), self.title.as_str(), self.kind.control())
            .describe(self.shown_description())
            .default_value(self.default.clone())
    }

    fn shown_description(&self) -> String {
        match (self.description.is_empty(), self.space_scoped) {
            (_, false) => self.description.clone(),
            (true, true) => THIS_SPACE.to_owned(),
            (false, true) => format!("{} · {THIS_SPACE}", self.description),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn dense() -> SettingSpec {
        SettingSpec::new(
            "git.dense",
            "Dense",
            SettingKind::Boolean,
            Value::Bool(true),
        )
    }

    #[test]
    fn a_row_carries_the_key_title_default_and_the_scope_in_its_description() {
        let cases = [
            (dense(), ""),
            (dense().described("Dense"), "Dense"),
            (dense().per_space(), "this Space"),
            (dense().described("Dense").per_space(), "Dense · this Space"),
        ];
        for (spec, shown) in cases {
            let row = spec.row();
            assert_eq!((row.key().as_str(), row.label()), ("git.dense", "Dense"));
            assert_eq!(row.default, Some(Value::Bool(true)));
            assert_eq!(row.description.as_deref(), Some(shown));
        }
    }
}
