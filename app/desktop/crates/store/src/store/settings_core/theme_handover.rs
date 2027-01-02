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
        while let Some(now) = self.next_roster(&known).await {
            self.serve(&now, &known);
            known = now;
        }
    }

    async fn next_roster(
        &self,
        known: &Roster,
    ) -> Option<Roster> {
        if held_themes::of(&locked(&self.values)).is_empty() {
            return None;
        }
        self.hub.until(|state| known.moved_in(state)).await
    }

    fn serve(
        self: &Arc<Self>,
        now: &Roster,
        known: &Roster,
    ) {
        for host in now.ready_since(known) {
            self.handle.spawn(Arc::clone(self).hand_to(host));
        }
        self.forget_themes(|space| now.has_lost(space));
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
            let answer = client.send(offer(&space, &theme)).await;
            self.settle(&space, answer.err().as_ref());
        }
    }

    fn settle(
        &self,
        space: &str,
        refusal: Option<&daemonapi::Error>,
    ) {
        let is_over = refusal.is_none_or(is_final);
        if let Some(refusal) = refusal {
            tracing::warn!(%space, %refusal, is_over, "the theme of a space was not taken");
        }
        if is_over {
            self.forget_themes(|held| held == space);
        }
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

    async fn polled(is_so: impl Fn() -> bool) {
        while !is_so() {
            tokio::task::yield_now().await;
        }
    }

    async fn until(is_so: impl Fn() -> bool) -> bool {
        tokio::time::timeout(DEADLINE, polled(is_so)).await.is_ok()
    }

    async fn kept_is(
        rig: &SettingsRig,
        wanted: &Value,
    ) {
        let is_kept = until(|| kept(rig) == *wanted).await;
        assert!(is_kept, "{} is not {wanted}", kept(rig));
    }

    fn kept(rig: &SettingsRig) -> Value {
        rig.core.flush();
        let text = rig.files.text(Path::new(SETTINGS_PATH)).unwrap();
        serde_json::from_str(&text).unwrap()
    }

    async fn heard(daemon: &FakeDaemon) {
        let is_offered = until(|| !offered(daemon).is_empty()).await;
        assert!(is_offered, "nothing was offered");
        tokio::task::yield_now().await;
    }

    type Case = (&'static [(&'static str, &'static str)], u16);

    async fn handed_over_from(
        themes: &[(&str, &str)],
        status: u16,
    ) {
        let far = FakeDaemon::shared();
        far.answer(("PATCH", FAR), status, r#"{"success":false,"error":"no"}"#);
        let rig = launch(&held(themes), vec![far_on(&far, LinkState::Live)]);
        kept_is(&rig, &handed_over()).await;
        assert_eq!(offered(&far).len(), themes.len());
        assert_eq!(offered(&rig.daemon), []);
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

    #[test]
    fn what_no_computer_can_ever_take_is_dropped_and_an_empty_key_goes() {
        const CASES: [Case; 3] = [(&[("bp", FAINT)], 400), (&[("bp", FAINT)], 404), (&[], 200)];
        let runtime = tokio::runtime::Runtime::new().expect("a runtime");
        for (themes, status) in CASES {
            runtime.block_on(handed_over_from(themes, status));
        }
    }
}
