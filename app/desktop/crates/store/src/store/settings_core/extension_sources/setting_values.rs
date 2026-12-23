use std::sync::Arc;

use crate::extensions::Command;
use crate::model::live::SettingScope;
use crate::model::live::State;
use crate::store::settings_core::SettingsCore;
use crate::store::settings_core::extension_sources::values::{held_value, json_value};

impl SettingsCore {
    pub(crate) fn extension_values(&self) -> Vec<(String, settings::Value)> {
        let scope = self.hub.read(State::setting_scope);
        self.extension_values_on(&scope)
    }

    pub(crate) fn extension_values_on(
        &self,
        scope: &SettingScope,
    ) -> Vec<(String, settings::Value)> {
        let Some(extensions) = self.host_extensions_on(&scope.engine) else {
            return Vec::new();
        };
        extensions
            .entries()
            .iter()
            .flat_map(|entry| entry.settings.iter())
            .filter_map(|decl| {
                let space = decl.space_of(scope.space.as_deref());
                let held = extensions.setting(&decl.key, space.as_deref())?;
                Some((decl.key.clone(), held_value(&held)?))
            })
            .collect()
    }

    pub(crate) fn put_extension_setting(
        self: &Arc<Self>,
        key: &settings::Key,
        value: &settings::Value,
    ) -> bool {
        let Some(extensions) = self.host_extensions() else {
            return false;
        };
        let entries = extensions.entries();
        let declared = entries
            .iter()
            .flat_map(|entry| entry.settings.iter())
            .find(|decl| decl.key == key.as_str());
        let Some((json, decl)) = json_value(value).zip(declared) else {
            return false;
        };
        let command = Command::PutSetting {
            key: key.as_str().to_owned(),
            value: json,
            space: decl.space_of(self.active_space().as_deref()),
        };
        self.run_extension_command(extensions, command);
        true
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;
    use settings::{Change, Key, Value};

    use crate::store::settings_core::extension_sources::tests::{
        DENSE, DENSE_PATH, WIDE, WIDE_PATH, choose, rig_with_settings, serve, written,
    };

    #[tokio::test]
    async fn a_space_scoped_setting_reads_and_writes_the_active_space_and_a_global_one_ignores_it()
    {
        let rig = rig_with_settings().await;
        let (dense, wide) = (Key::new(DENSE), Key::new(WIDE));
        let on = Some(Value::Bool(true));
        assert_eq!(rig.core.get(&dense), on);
        assert_eq!(rig.core.get(&wide), on);
        choose(&rig, "q");
        assert_eq!(rig.core.get(&dense), None);
        assert_eq!(rig.core.get(&wide), on);
        rig.core.set(&dense, Value::Bool(false));
        rig.core.set(&wide, Value::Bool(false));
        rig.called(DENSE_PATH).await;
        rig.called(WIDE_PATH).await;
        let sent = written(&rig);
        let dense_body = json!({"value": false, "space": "q"});
        let wide_body = json!({"value": false});
        assert!(sent.contains(&(DENSE_PATH.to_owned(), Some(dense_body))));
        assert!(sent.contains(&(WIDE_PATH.to_owned(), Some(wide_body))));
    }

    #[tokio::test]
    async fn an_extension_that_comes_back_announces_the_values_it_now_holds() {
        let rig = rig_with_settings().await;
        let wide = Key::new(WIDE);
        rig.changes_until(|all| all.contains(&Change::Setting(wide.clone(), Value::Bool(true))))
            .await;
        let extensions = rig.core.host_extensions().unwrap();
        rig.extensions.ok(
            "GET",
            "/v1/extensions/contributions",
            r#"{"extensions":[]}"#,
        );
        extensions.connect().await.unwrap();
        rig.core.take_changes();
        serve(&rig, r#"[{"key":"git.wide","value":"false"}]"#);
        extensions.connect().await.unwrap();
        rig.changes_until(|all| all.contains(&Change::Setting(wide.clone(), Value::Bool(false))))
            .await;
    }
}
