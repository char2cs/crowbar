use std::sync::{Arc, Weak};

use settings::Change;

use super::values::held_value;
use crate::extensions::{HostExtensions, SettingDecl};
use crate::model::live::Hub;
use crate::model::sidebar::reads::active_project;
use crate::store::settings_core::SettingsCore;

pub(super) async fn watch(
    hub: Arc<Hub>,
    core: Weak<SettingsCore>,
    mut active: Option<String>,
) {
    while announce_after(&hub, &core, &mut active).await {}
}

async fn announce_after(
    hub: &Hub,
    core: &Weak<SettingsCore>,
    active: &mut Option<String>,
) -> bool {
    let Some(now) = after(hub, active.as_deref()).await else {
        return false;
    };
    *active = now;
    announce(core)
}

async fn after(
    hub: &Hub,
    active: Option<&str>,
) -> Option<Option<String>> {
    hub.until(|state| {
        let now = active_project(state).map(|project| project.as_str().to_owned());
        (now.as_deref() != active).then_some(now)
    })
    .await
}

fn announce(core: &Weak<SettingsCore>) -> bool {
    let Some(core) = core.upgrade() else {
        return false;
    };
    core.announce_space_values();
    true
}

impl SettingsCore {
    fn announce_space_values(&self) {
        let Some(extensions) = self.host_extensions() else {
            return;
        };
        let entries = extensions.entries();
        let scoped: Vec<&SettingDecl> = entries
            .iter()
            .flat_map(|entry| entry.settings.iter())
            .filter(|decl| decl.space_scoped())
            .collect();
        if scoped
            .iter()
            .any(|decl| extensions.reset_anywhere(&decl.key))
        {
            self.push(Change::Extensions);
        }
        for decl in scoped {
            self.announce_value(&extensions, decl);
        }
    }

    pub(super) fn announce_reset_values(&self) {
        let Some(extensions) = self.host_extensions() else {
            return;
        };
        let active = self.active_space();
        let entries = extensions.entries();
        let reset = entries
            .iter()
            .flat_map(|entry| entry.settings.iter())
            .filter(|decl| {
                extensions.is_reset(&decl.key, decl.space_of(active.as_deref()).as_deref())
            });
        for decl in reset {
            self.announce_value(&extensions, decl);
        }
    }

    fn announce_value(
        &self,
        extensions: &HostExtensions,
        decl: &SettingDecl,
    ) {
        let space = decl.space_of(self.active_space().as_deref());
        let held = extensions
            .setting(&decl.key, space.as_deref())
            .and_then(|json| held_value(&json));
        let key = settings::Key::new(decl.key.as_str());
        self.push(match held {
            Some(value) => Change::Setting(key, value),
            None => Change::Cleared(key),
        });
    }
}

#[cfg(test)]
mod tests {
    use settings::{Change, Key, Value};

    use super::super::tests::{DENSE, WIDE, choose, rig_holding, rig_with_settings};

    #[tokio::test]
    async fn leaving_a_space_whose_setting_was_reset_rebuilds_the_pages() {
        let rig =
            rig_holding(r#"[{"key":"git.dense","space":"p","value":"false","reset":true}]"#).await;
        rig.changes_until(|all| all.contains(&Change::Extensions))
            .await;
        rig.core.take_changes();
        choose(&rig, "q");
        rig.changes_until(|all| all.contains(&Change::Extensions))
            .await;
    }

    #[tokio::test]
    async fn switching_the_active_space_announces_each_space_scoped_value_to_an_open_page() {
        let rig = rig_with_settings().await;
        let dense = Key::new(DENSE);
        rig.core.take_changes();
        choose(&rig, "q");
        let changes = rig
            .changes_until(|all| all.contains(&Change::Cleared(dense.clone())))
            .await;
        let wide = Key::new(WIDE);
        assert!(
            !changes
                .iter()
                .any(|change| matches!(change, Change::Setting(key, _) | Change::Cleared(key) if *key == wide))
        );
        choose(&rig, "p");
        rig.changes_until(|all| all.contains(&Change::Setting(dense.clone(), Value::Bool(true))))
            .await;
    }
}
