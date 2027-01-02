mod held_themes;
mod roster;

use std::sync::Arc;

use daemonapi::{Call, Route};
use serde_json::json;

use crate::store::settings_core::theme_handover::roster::Roster;
use crate::store::settings_core::{SettingsCore, locked};

const DAMAGED: u16 = 400;
const NO_SUCH_SPACE: u16 = 404;

impl SettingsCore {
    pub(crate) fn hand_over_themes(self: &Arc<Self>) {
        self.forget_themes(|_| false);
        if held_themes::of(&locked(&self.values)).is_empty() {
            return;
        }
        self.handle.spawn(Arc::clone(self).hand_over_while_held());
    }

    async fn hand_over_while_held(self: Arc<Self>) {
        let mut known = Roster::default();
        while !held_themes::of(&locked(&self.values)).is_empty() {
            let moved = self.hub.until(|state| known.moved_in(state)).await;
            let Some(now) = moved else {
                return;
            };
            for host in now.ready_since(&known) {
                self.handle.spawn(Arc::clone(&self).hand_to(host));
            }
            self.forget_themes(|space| now.has_lost(space));
            known = now;
        }
    }

    async fn hand_to(
        self: Arc<Self>,
        host: String,
    ) {
        let reached = self.hub.read(|state| roster::reached(state, &host));
        let Some((client, spaces)) = reached else {
            return;
        };
        let held = held_themes::of(&locked(&self.values));
        for (space, theme) in held.into_iter().filter(|held| spaces.contains(&held.0)) {
            match client.send(offer(&space, &theme)).await {
                Ok(_) => self.forget_themes(|held| held == space),
                Err(refusal) => self.keep_or_drop(&space, &refusal),
            }
        }
    }

    fn keep_or_drop(
        &self,
        space: &str,
        refusal: &daemonapi::Error,
    ) {
        if is_final(refusal) {
            tracing::warn!(%space, %refusal, "the theme of a space was dropped");
            return self.forget_themes(|held| held == space);
        }
        tracing::warn!(%space, %refusal, "the theme of a space was not handed over yet");
    }

    fn forget_themes(
        &self,
        is_done: impl Fn(&str) -> bool,
    ) {
        self.edit_saved(None, |values| held_themes::forget(values, is_done));
    }
}

fn is_final(refusal: &daemonapi::Error) -> bool {
    matches!(
        refusal,
        daemonapi::Error::Refused {
            status: DAMAGED | NO_SUCH_SPACE,
            ..
        }
    )
}

fn offer(
    space: &str,
    theme: &str,
) -> Call {
    Call::patch(Route::space(space)).json(json!({"offeredTheme": theme}))
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::sync::Arc;

    use daemonapi::{FakeDaemon, Frame};
    use serde_json::{Value, json};

    use crate::model::live::{HostSlot, LinkState};
    use crate::test_support::{Route, SETTINGS_PATH, SettingsRig, box_slot};

    const NEAR: &str = "/v1/spaces/p";
    const FAR: &str = "/v1/spaces/bp";
    const TAKES: Route = ("PATCH", NEAR, "{}");
    const FAINT: &str = r#"{"opacity":0.5}"#;
    const DEADLINE: std::time::Duration = std::time::Duration::from_secs(5);

    fn held(themes: &[(&str, &str)]) -> Value {
        let themes = themes.iter().map(|(space, theme)| (*space, json!(theme)));
        let themes: serde_json::Map<String, Value> = themes
            .map(|(space, theme)| (space.to_owned(), theme))
            .collect();
        json!({"themeMode": "dark", "spaceThemes": themes})
    }

    fn handed_over() -> Value {
        json!({"themeMode": "dark"})
    }

    fn far_on(
        daemon: &Arc<FakeDaemon>,
        link: LinkState,
    ) -> HostSlot {
        let mut slot = box_slot(Arc::<FakeDaemon>::clone(daemon));
        let synced = r#"{"t":"synced","scope":"spaces","unread":[]}"#;
        slot.store.apply(Frame::decode(synced).unwrap());
        slot.link = link;
        slot
    }

    fn launch(
        stored: &Value,
        hosts: Vec<HostSlot>,
    ) -> SettingsRig {
        let seed = (Some(stored.to_string()), hosts);
        let rig =
            SettingsRig::open_seeded((LinkState::Live, &[TAKES]), (seed.0.as_deref(), seed.1));
        rig.core.hand_over_themes();
        rig
    }

    fn offered(daemon: &FakeDaemon) -> Vec<(String, Option<Value>)> {
        let seen = daemon.seen().into_iter();
        seen.filter(|call| call.method == "PATCH")
            .map(|call| (call.path, call.body))
            .collect()
    }

    fn offer_of(
        path: &str,
        theme: &str,
    ) -> Vec<(String, Option<Value>)> {
        vec![(path.to_owned(), Some(json!({"offeredTheme": theme})))]
    }

    async fn kept_is(
        rig: &SettingsRig,
        wanted: &Value,
    ) {
        let waited = tokio::time::timeout(DEADLINE, async {
            while kept(rig) != *wanted {
                tokio::task::yield_now().await;
            }
        });
        assert!(waited.await.is_ok(), "{} is not {wanted}", kept(rig));
    }

    fn kept(rig: &SettingsRig) -> Value {
        rig.core.flush();
        let text = rig.files.text(Path::new(SETTINGS_PATH)).unwrap();
        serde_json::from_str(&text).unwrap()
    }

    async fn heard(daemon: &FakeDaemon) {
        let waited = tokio::time::timeout(DEADLINE, async {
            while offered(daemon).is_empty() {
                tokio::task::yield_now().await;
            }
        });
        assert!(waited.await.is_ok(), "nothing was offered");
        tokio::task::yield_now().await;
    }

    #[tokio::test]
    async fn each_theme_goes_to_its_own_computer_once_that_is_connected() {
        let far = FakeDaemon::shared();
        far.ok("PATCH", FAR, "{}");
        let stored = held(&[("p", "{}"), ("bp", FAINT), ("gone", FAINT)]);
        let rig = launch(&stored, vec![far_on(&far, LinkState::Connecting)]);
        let waiting = held(&[("bp", FAINT), ("gone", FAINT)]);
        kept_is(&rig, &waiting).await;
        assert_eq!(offered(&rig.daemon), offer_of(NEAR, "{}"));
        assert_eq!(offered(&far), []);
        rig.core
            .hub
            .edit(|state| state.link("box", LinkState::Live));
        kept_is(&rig, &handed_over()).await;
        assert_eq!(offered(&far), offer_of(FAR, FAINT));
        assert_eq!(offered(&rig.daemon).len(), 1, "once");
    }

    #[tokio::test]
    async fn a_theme_that_was_not_taken_is_offered_when_its_computer_comes_back() {
        let far = FakeDaemon::shared();
        far.answer(("PATCH", FAR), 503, r#"{"success":false,"error":"busy"}"#);
        let stored = held(&[("bp", FAINT)]);
        let rig = launch(&stored, vec![far_on(&far, LinkState::Live)]);
        heard(&far).await;
        assert_eq!(kept(&rig), stored);
        far.ok("PATCH", FAR, "{}");
        rig.core
            .hub
            .edit(|state| state.link("box", LinkState::Down));
        tokio::task::yield_now().await;
        rig.core
            .hub
            .edit(|state| state.link("box", LinkState::Live));
        kept_is(&rig, &handed_over()).await;
    }

    #[tokio::test]
    async fn a_theme_no_computer_can_ever_take_is_dropped() {
        for status in [400, 404] {
            let far = FakeDaemon::shared();
            far.answer(("PATCH", FAR), status, r#"{"success":false,"error":"no"}"#);
            let hosts = vec![far_on(&far, LinkState::Live)];
            let rig = launch(&held(&[("bp", FAINT)]), hosts);
            kept_is(&rig, &handed_over()).await;
        }
    }

    #[tokio::test]
    async fn settings_without_themes_offer_nothing_and_an_empty_key_goes() {
        for stored in [handed_over(), held(&[])] {
            let rig = launch(&stored, Vec::new());
            kept_is(&rig, &handed_over()).await;
            assert_eq!(offered(&rig.daemon), []);
        }
    }
}
