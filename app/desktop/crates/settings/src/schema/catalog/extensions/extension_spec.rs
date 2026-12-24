use crate::schema::catalog::extensions::command_spec::CommandSpec;
use crate::schema::catalog::extensions::setting_spec::SettingSpec;

#[derive(Debug, Clone, PartialEq)]
pub struct ExtensionSpec {
    pub(super) id: String,
    pub(super) name: String,
    pub(super) settings: Vec<SettingSpec>,
    pub(super) commands: Vec<CommandSpec>,
    pub(super) reset: Vec<String>,
    pub(super) settings_page: Option<String>,
    pub(super) declared: bool,
}

impl ExtensionSpec {
    pub fn new(
        id: impl Into<String>,
        name: impl Into<String>,
    ) -> Self {
        Self {
            id: id.into(),
            name: name.into(),
            settings: Vec::new(),
            commands: Vec::new(),
            reset: Vec::new(),
            settings_page: None,
            declared: true,
        }
    }

    #[must_use]
    pub fn setting(
        mut self,
        setting: SettingSpec,
    ) -> Self {
        self.settings.push(setting);
        self
    }

    #[must_use]
    pub fn command(
        mut self,
        id: impl Into<String>,
        title: impl Into<String>,
        chord: impl Into<String>,
    ) -> Self {
        self.commands.push(CommandSpec {
            id: id.into(),
            title: title.into(),
            chord: chord.into(),
        });
        self
    }

    pub(in crate::schema::catalog) fn name(&self) -> &str {
        &self.name
    }

    pub(in crate::schema::catalog) fn commands(&self) -> &[CommandSpec] {
        &self.commands
    }

    #[must_use]
    pub fn settings_page(
        mut self,
        entry: impl Into<String>,
    ) -> Self {
        self.settings_page = Some(entry.into());
        self
    }

    #[must_use]
    pub fn undeclared(mut self) -> Self {
        self.declared = false;
        self
    }

    #[must_use]
    pub fn reset_titles(
        mut self,
        titles: impl IntoIterator<Item = String>,
    ) -> Self {
        self.reset.extend(titles);
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::catalog::extensions::setting_kind::SettingKind;
    use crate::values::Value;

    fn flag(key: &str) -> SettingSpec {
        SettingSpec::new(key, key, SettingKind::Boolean, Value::Bool(false))
    }

    #[test]
    fn commands_append_in_order_with_their_title_and_chord() {
        let spec = ExtensionSpec::new("git", "Git")
            .command("git.openReview", "Open branch review", "")
            .command("git.showChanges", "Show changes", "mod+3");
        let listed: Vec<(&str, &str, &str)> = spec
            .commands()
            .iter()
            .map(|command| {
                (
                    command.id.as_str(),
                    command.title.as_str(),
                    command.chord.as_str(),
                )
            })
            .collect();
        assert_eq!(
            listed,
            [
                ("git.openReview", "Open branch review", ""),
                ("git.showChanges", "Show changes", "mod+3"),
            ]
        );
        assert_eq!(spec.name(), "Git");
    }

    #[test]
    fn settings_and_reset_titles_append_in_order() {
        let spec = ExtensionSpec::new("git", "Git")
            .setting(flag("git.a"))
            .setting(flag("git.b"))
            .reset_titles(["A".to_owned()])
            .settings_page("ui/index.html#settings");
        let keys: Vec<&str> = spec.settings.iter().map(|s| s.key.as_str()).collect();
        assert_eq!((spec.id.as_str(), spec.name.as_str()), ("git", "Git"));
        assert_eq!(keys, ["git.a", "git.b"]);
        assert_eq!(spec.reset, ["A"]);
        assert_eq!(
            spec.settings_page.as_deref(),
            Some("ui/index.html#settings")
        );
    }
}
