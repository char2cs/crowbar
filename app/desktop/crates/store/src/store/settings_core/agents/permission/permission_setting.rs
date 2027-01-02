use std::sync::Arc;

use daemonapi::Call;
use settings::{Change, Key, Value};

use crate::model::live::{Asked, Outcome};
use crate::store::settings_core::access::page::Page;

use crate::store::settings_core::agents::permission::permission_key::{
    PERMISSION, PERMISSION_PATH,
};
use crate::store::settings_core::devices::engine_target::EngineTarget;
use crate::store::settings_core::{SettingsCore, locked};

const REFUSED_TITLE: &str = "Couldn't change the permission level";

impl SettingsCore {
    pub(crate) fn restore(
        &self,
        key: &str,
        previous: Option<Value>,
    ) {
        let mut values = locked(&self.values);
        match previous {
            Some(value) => values.insert(key.to_owned(), value),
            None => values.remove(key),
        };
    }

    pub(crate) fn send_permission(
        self: &Arc<Self>,
        target: EngineTarget,
        previous: Option<Value>,
        level: String,
    ) {
        let core = Arc::clone(self);
        self.handle
            .spawn(async move { core.put_permission(&target, level, previous).await });
    }

    async fn put_permission(
        &self,
        target: &EngineTarget,
        level: String,
        previous: Option<Value>,
    ) {
        let call = Call::put(PERMISSION_PATH).json(serde_json::json!({"level": level}));
        let Err(error) = target.client.send(call).await else {
            return;
        };
        if error.answer_lost() {
            return self.read_anew(target, Page::Permission).await;
        }
        self.refuse_permission(target, error, previous);
        self.read_permission(target).await;
    }

    fn refuse_permission(
        &self,
        target: &EngineTarget,
        error: daemonapi::Error,
        previous: Option<Value>,
    ) {
        tracing::warn!(%error, "the default permission level was not saved");
        let kept = self.keep(target, || self.restore(PERMISSION, previous.clone()));
        if kept.is_some() {
            let key = Key::new(PERMISSION);
            let cleared = Change::Cleared(key.clone());
            self.push(previous.map_or(cleared, |old| Change::Setting(key, old)));
        }
        let refused = Outcome::Refused {
            title: REFUSED_TITLE.to_owned(),
            reason: crate::Error::Daemon(error).reason(),
        };
        self.answer_from(target, Asked::Setting(Key::new(PERMISSION)), refused);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{AGENTS, LEVEL_GUARDED, SettingsRig, level};

    type Route = (&'static str, &'static str, &'static str);

    const FAULT: &str = r#"{"success":false,"error":"rig fault"}"#;

    fn refusing(routes: &[Route]) -> SettingsRig {
        let rig = SettingsRig::open(routes);
        rig.daemon.answer(("PUT", PERMISSION_PATH), 500, FAULT);
        rig
    }

    fn pick(
        rig: &SettingsRig,
        level: &str,
    ) {
        let key = Key::new(PERMISSION);
        rig.core.set(&key, Value::Text(level.into()));
    }

    const STUCK: std::time::Duration = std::time::Duration::from_secs(5);

    async fn refusals(
        rig: &SettingsRig,
        count: usize,
    ) {
        while locked(&rig.told).len() < count {
            tokio::task::yield_now().await;
        }
    }

    async fn until_refused(
        rig: &SettingsRig,
        count: usize,
    ) {
        let waited = tokio::time::timeout(STUCK, refusals(rig, count)).await;
        assert!(waited.is_ok(), "the refusal was never told");
    }

    type Case = (&'static [Route], Option<&'static str>);

    const CASES: [Case; 2] = [
        (&[LEVEL_GUARDED, AGENTS], Some("guarded")),
        (&[AGENTS], None),
    ];

    fn taken_back(saved: Option<&str>) -> Change {
        let key = Key::new(PERMISSION);
        let cleared = Change::Cleared(key.clone());
        let value = saved.map(|level| Value::Text(level.into()));
        value.map_or(cleared, |value| Change::Setting(key, value))
    }

    async fn refused_once((routes, saved): Case) {
        let rig = refusing(routes);
        rig.agents_ready().await;
        pick(&rig, "full-auto");
        until_refused(&rig, 1).await;
        assert!(rig.core.take_changes().contains(&taken_back(saved)));
        assert_eq!(level(&rig.core).as_deref(), saved);
        let asked = Asked::Setting(Key::new(PERMISSION));
        let told = Outcome::Refused {
            title: REFUSED_TITLE.to_owned(),
            reason: "rig fault".to_owned(),
        };
        assert_eq!(*locked(&rig.told), [told.answering(asked)]);
    }

    #[tokio::test]
    async fn a_refused_level_goes_back_to_what_was_saved_and_says_why() {
        let [read, unread] = CASES;
        refused_once(read).await;
        refused_once(unread).await;
    }

    #[tokio::test]
    async fn two_refused_picks_end_on_the_daemons_level() {
        let rig = refusing(&[LEVEL_GUARDED, AGENTS]);
        rig.agents_ready().await;
        pick(&rig, "trusted");
        pick(&rig, "full-auto");
        until_refused(&rig, 2).await;
        let guarded = |core: &SettingsCore| level(core).as_deref() == Some("guarded");
        let reread = tokio::time::timeout(STUCK, rig.until(guarded)).await;
        assert!(reread.is_ok(), "an unsaved pick stayed");
        assert_eq!(level(&rig.core).as_deref(), Some("guarded"));
    }
}
