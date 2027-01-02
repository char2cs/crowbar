use serde::Deserialize;
use serde_json::Value;

use crate::{ActionState, Confirm, Placement, Visibility};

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
    pub placement: Placement,
    pub on: Visibility,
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
    #[serde(default)]
    pub hold: bool,
    #[serde(default)]
    pub opens: Option<Value>,
    #[serde(skip, default = "enabled_by_default")]
    pub enabled: bool,
    #[serde(skip)]
    pub checked: Option<bool>,
    #[serde(skip)]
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
        states: &[ActionState],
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

    pub fn tooltip_text(&self) -> String {
        let base = self.tooltip.as_deref().unwrap_or(&self.label);
        if self.extension_name.is_empty() {
            return base.to_owned();
        }
        format!("{base}{TOOLTIP_SEPARATOR}{}", self.extension_name)
    }

    #[must_use]
    pub fn in_menu(self) -> Self {
        Self {
            placement: Placement::Menu,
            order: None,
            ..self
        }
    }

    pub fn is_destructive(&self) -> bool {
        let warns = self.confirm.as_ref();
        self.hold || warns.is_some_and(|confirm| confirm.destructive)
    }

    pub fn opens_the_same_as(
        &self,
        other: &Self,
    ) -> bool {
        self.opens.is_some() && (&self.extension, &self.opens) == (&other.extension, &other.opens)
    }

    fn is_shown(
        &self,
        state: Option<&ActionState>,
        owner: Option<&str>,
    ) -> bool {
        match self.on {
            Visibility::Always => true,
            Visibility::Owned => owner == Some(self.extension.as_str()),
            Visibility::Stated => state.is_some(),
        }
    }

    fn merged(
        &self,
        state: Option<&ActionState>,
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

    fn states(json: &str) -> Vec<ActionState> {
        ActionState::read_all(json).unwrap_or_default()
    }

    fn ids(actions: &[Action]) -> Vec<&str> {
        actions.iter().map(|action| action.id.as_str()).collect()
    }

    #[test]
    fn declared_items_are_read_and_malformed_ones_skipped() {
        assert_eq!(
            declared().len(),
            3,
            "the bad visibility and the hologram are skipped"
        );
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
    fn what_takes_its_row_away_or_warns_of_harm_is_destructive() {
        let cases = [
            (r#""hold":true"#, true),
            (r#""confirm":{"title":"Sure?","destructive":true}"#, true),
            (r#""confirm":{"title":"Sure?"}"#, false),
            (r#""icon":"x""#, false),
        ];
        for (part, expected) in cases {
            let json = format!(
                r#"[{{"id":"a","placement":"hover","on":"always","order":"before:b",{part}}}]"#
            );
            let action = Action::read_all(&json).unwrap_or_default().remove(0);
            assert_eq!(action.is_destructive(), expected, "{part}");
            let listed = action.in_menu();
            assert_eq!((listed.placement, listed.order), (Placement::Menu, None));
        }
    }

    #[test]
    fn two_actions_open_the_same_only_if_one_extension_says_so() {
        let action = |opens: &str, extension: &str| {
            let json = format!(r#"[{{"id":"a","placement":"menu","on":"always"{opens}}}]"#);
            let all = Action::read_all(&json).unwrap_or_default();
            let one = all.into_iter().next().expect("it is read");
            one.of_extension(extension, "")
        };
        let import = r#","opens":{"newThread":{"mode":"import"}}"#;
        let cases = [
            ((import, "git"), true),
            ((import, "other"), false),
            ((r#","opens":{"modal":"discard"}"#, "git"), false),
            (("", "git"), false),
        ];
        for ((opens, extension), same) in cases {
            let other = action(opens, extension);
            let found = action(import, "git").opens_the_same_as(&other);
            assert_eq!(found, same, "{extension} {opens}");
        }
        assert!(!action("", "git").opens_the_same_as(&action("", "git")));
    }

    #[test]
    fn every_tooltip_names_its_extension() {
        let shown = Action::resolve_all(&declared(), &[], Some("git"));
        let tooltips: Vec<String> = shown.iter().map(Action::tooltip_text).collect();
        assert_eq!(tooltips, ["Import branches · Git", "Lock · Git"]);
    }
}
