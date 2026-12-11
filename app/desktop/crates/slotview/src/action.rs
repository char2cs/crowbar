use serde::Deserialize;
use serde_json::Value;

use crate::Confirm;

const ON_ALWAYS: &str = "always";
const ON_OWNED: &str = "owned";
const ON_STATED: &str = "stated";
const PLACEMENT_HOVER: &str = "hover";
const PLACEMENT_MENU: &str = "menu";
const TOOLTIP_SEPARATOR: &str = " · ";

fn enabled_by_default() -> bool {
    true
}

#[derive(Clone, Debug, Deserialize, Eq, PartialEq)]
#[serde(rename_all = "camelCase")]
pub struct Action {
    pub id: String,
    #[serde(default)]
    pub extension: String,
    #[serde(default)]
    pub extension_name: String,
    #[serde(default)]
    pub placement: String,
    #[serde(default)]
    pub on: String,
    #[serde(default)]
    pub label: String,
    #[serde(default)]
    pub icon: Option<String>,
    #[serde(default)]
    pub tooltip: Option<String>,
    #[serde(default)]
    pub order: Option<String>,
    #[serde(default)]
    pub parent: Option<String>,
    #[serde(default)]
    pub confirm: Option<Confirm>,
    #[serde(default = "enabled_by_default")]
    pub enabled: bool,
    #[serde(default)]
    pub checked: Option<bool>,
    #[serde(default)]
    pub params: Vec<(String, String)>,
}

impl Action {
    pub fn read_all(json: &str) -> Result<Vec<Self>, serde_json::Error> {
        let entries: Vec<Value> = serde_json::from_str(json)?;
        Ok(entries
            .into_iter()
            .filter_map(|entry| serde_json::from_value(entry).ok())
            .collect())
    }

    #[must_use]
    pub fn of_extension(
        self,
        id: &str,
        name: &str,
    ) -> Self {
        Self {
            extension: id.to_owned(),
            extension_name: name.to_owned(),
            ..self
        }
    }

    pub fn resolve_all(
        declared: &[Self],
        states: &[Self],
        owner: Option<&str>,
    ) -> Vec<Self> {
        declared
            .iter()
            .filter_map(|action| {
                let state = states.iter().find(|state| state.id == action.id);
                action.is_shown(state, owner).then(|| action.merged(state))
            })
            .collect()
    }

    pub fn is_hover(&self) -> bool {
        self.placement == PLACEMENT_HOVER
    }

    pub fn is_menu(&self) -> bool {
        self.placement == PLACEMENT_MENU
    }

    pub fn tooltip_text(&self) -> String {
        let base = self.tooltip.as_deref().unwrap_or(&self.label);
        if self.extension_name.is_empty() {
            return base.to_owned();
        }
        format!("{base}{TOOLTIP_SEPARATOR}{}", self.extension_name)
    }

    fn is_shown(
        &self,
        state: Option<&Self>,
        owner: Option<&str>,
    ) -> bool {
        match self.on.as_str() {
            ON_ALWAYS => true,
            ON_OWNED => owner == Some(self.extension.as_str()),
            ON_STATED => state.is_some(),
            _ => false,
        }
    }

    fn merged(
        &self,
        state: Option<&Self>,
    ) -> Self {
        let Some(state) = state else {
            return self.clone();
        };
        let label = Some(&state.label)
            .filter(|label| !label.is_empty())
            .unwrap_or(&self.label);
        Self {
            label: label.clone(),
            tooltip: state.tooltip.clone().or_else(|| self.tooltip.clone()),
            confirm: self
                .confirm
                .as_ref()
                .map(|confirm| confirm.filled(&state.params)),
            enabled: state.enabled,
            checked: state.checked,
            params: state.params.clone(),
            ..self.clone()
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const DECLARED: &str = r#"[
        {"id":"git.detach","placement":"hover","on":"stated","label":"Detach","icon":"link-break",
         "confirm":{"title":"Detach to manage {branch}","body":"b","confirmLabel":"Detach"}},
        {"id":"git.import","placement":"hover","on":"owned","label":"Import","tooltip":"Import branches"},
        {"id":"git.lock","placement":"menu","on":"always","label":"Lock"},
        {"id":"git.bad","placement":"menu","on":"sometimes","label":"Bad"},
        {"hologram":true}
    ]"#;

    fn declared() -> Vec<Action> {
        Action::read_all(DECLARED)
            .unwrap_or_default()
            .into_iter()
            .map(|action| action.of_extension("git", "Git"))
            .collect()
    }

    fn states(json: &str) -> Vec<Action> {
        Action::read_all(json).unwrap_or_default()
    }

    fn ids(actions: &[Action]) -> Vec<&str> {
        actions.iter().map(|action| action.id.as_str()).collect()
    }

    #[test]
    fn declared_items_are_read_and_malformed_ones_skipped() {
        assert_eq!(declared().len(), 4, "the hologram is skipped");
        assert!(Action::read_all("{}").is_err(), "not a list");
    }

    #[test]
    fn visibility_follows_on_owner_and_pushed_state() {
        let stated = r#"[{"id":"git.detach","enabled":true}]"#;
        let cases = [
            ("nothing stated, not owner", "[]", None, vec!["git.lock"]),
            ("owner", "[]", Some("git"), vec!["git.import", "git.lock"]),
            ("other owner", "[]", Some("other"), vec!["git.lock"]),
            (
                "stated",
                stated,
                Some("git"),
                vec!["git.detach", "git.import", "git.lock"],
            ),
        ];
        for (name, pushed, owner, expected) in cases {
            let shown = Action::resolve_all(&declared(), &states(pushed), owner);
            assert_eq!(ids(&shown), expected, "{name}");
        }
    }

    #[test]
    fn pushed_state_sets_enabled_checked_label_tooltip_and_fills_confirm() {
        let pushed = r#"[{"id":"git.detach","enabled":false,"checked":true,"label":"Detach main","tooltip":"Held by /w","params":[["branch","main"]]}]"#;
        let shown = Action::resolve_all(&declared(), &states(pushed), None);
        let facts = shown.first().map(|action| {
            (
                action.enabled,
                action.checked,
                action.label.as_str(),
                action.tooltip_text(),
                action.confirm.as_ref().map(|confirm| confirm.title.clone()),
            )
        });
        let expected = (
            false,
            Some(true),
            "Detach main",
            "Held by /w · Git".to_owned(),
            Some("Detach to manage main".to_owned()),
        );
        assert_eq!(facts, Some(expected));
    }

    #[test]
    fn every_tooltip_names_its_extension() {
        let shown = Action::resolve_all(&declared(), &[], Some("git"));
        let tooltips: Vec<String> = shown.iter().map(Action::tooltip_text).collect();
        assert_eq!(tooltips, ["Import branches · Git", "Lock · Git"]);
    }
}
