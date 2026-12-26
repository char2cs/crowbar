use serde::Deserialize;
use serde_json::Value;
use settings::{SettingKind, SettingSpec, Value as Held};

const SPACE_SCOPE: &str = "space";

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct SettingDecl {
    pub key: String,
    #[serde(default)]
    pub section: String,
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub description: String,
    #[serde(default, rename = "type")]
    pub kind: String,
    #[serde(default)]
    pub default: Value,
    #[serde(default)]
    pub scope: String,
}

impl SettingDecl {
    pub(crate) fn spec(&self) -> Option<SettingSpec> {
        let (kind, default) = match (self.kind.as_str(), &self.default) {
            ("boolean", default) => (SettingKind::Boolean, Held::Bool(default.as_bool()?)),
            ("number", default) => (SettingKind::Number, Held::Number(default.as_f64()?)),
            ("string", default) => (
                SettingKind::String,
                Held::Text(default.as_str()?.to_owned()),
            ),
            ("path", default) => (SettingKind::Path, Held::Text(default.as_str()?.to_owned())),
            _ => return None,
        };
        let spec = SettingSpec::new(self.key.as_str(), self.heading(), kind, default)
            .in_section(self.section.as_str())
            .described(self.description.as_str());
        if !self.space_scoped() {
            return Some(spec);
        }
        Some(spec.per_space())
    }

    pub(crate) fn heading(&self) -> &str {
        Some(self.title.as_str())
            .filter(|title| !title.is_empty())
            .unwrap_or(&self.key)
    }

    pub(crate) fn space_scoped(&self) -> bool {
        self.scope == SPACE_SCOPE
    }

    pub(crate) fn space_of(
        &self,
        active: Option<&str>,
    ) -> Option<String> {
        active.filter(|_| self.space_scoped()).map(str::to_owned)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn decl(json: &str) -> SettingDecl {
        serde_json::from_str(json).unwrap()
    }

    #[test]
    fn a_declared_setting_becomes_a_spec_of_its_type_and_unknown_types_are_dropped() {
        let cases = [
            (r#"{"key":"a.on","type":"boolean","default":true}"#, true),
            (r#"{"key":"a.n","type":"number","default":2.5}"#, true),
            (
                r#"{"key":"a.s","type":"string","default":"x","scope":"space"}"#,
                true,
            ),
            (r#"{"key":"a.p","type":"path","default":""}"#, true),
            (r#"{"key":"a.o","type":"object","default":{}}"#, false),
            (r#"{"key":"a.b","type":"boolean","default":"yes"}"#, false),
        ];
        for (json, kept) in cases {
            assert_eq!(decl(json).spec().is_some(), kept, "{json}");
        }
    }

    #[test]
    fn only_a_space_scoped_setting_takes_the_active_space() {
        let global = decl(r#"{"key":"a.on","type":"boolean","default":true}"#);
        let scoped = decl(r#"{"key":"a.on","type":"boolean","default":true,"scope":"space"}"#);
        assert_eq!(global.space_of(Some("s1")), None);
        assert_eq!(scoped.space_of(Some("s1")).as_deref(), Some("s1"));
        assert_eq!(scoped.space_of(None), None);
    }
}
