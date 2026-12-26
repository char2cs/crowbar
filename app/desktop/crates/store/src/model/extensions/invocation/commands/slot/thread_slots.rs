use std::collections::BTreeSet;

use protocol::{AttachmentType, BlockRenderer, Chip, ComposerAction, Notice, SlotItems};
use slotview::ActionState;

use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::views::entry_view::EntryView;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::invocation::commands::composer_actions;
use crate::extensions::invocation::commands::slot::{attachment_slots, block_renderer_slots};

use crate::extensions::runtime::follow::change_feed::pushed::Pushed;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;
use crate::model::live::{HostSlot, State};
use crate::slots::DecorationKind;
use crate::store::Store;

const CHIPS_SURFACE: &str = "thread-header.chips";
const NOTICES_SURFACE: &str = "thread.notices";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ThreadSlots {
    pub chips: SlotItems<Chip>,
    pub notices: SlotItems<Notice>,
    pub composer_actions: SlotItems<ComposerAction>,
    pub attachment_types: SlotItems<AttachmentType>,
    pub block_renderers: SlotItems<BlockRenderer>,
}

impl Store {
    pub fn thread_slots(
        &self,
        thread: &str,
    ) -> Option<ThreadSlots> {
        self.hub.read(|state| of(state, thread))
    }
}

fn of(
    state: &State,
    thread: &str,
) -> Option<ThreadSlots> {
    let space = crate::model::live::chat_project::of(state, thread)?;
    let slot = crate::model::sidebar::reads::host_of(state, &space)?;
    let pushed = Pushed::new(slot, &space, thread);
    let entries = pushed.entries();
    let states: SlotItems<Vec<ActionState>> =
        pushed.on(composer_actions::SURFACE, DecorationKind::Actions);
    Some(ThreadSlots {
        chips: pushed.on(CHIPS_SURFACE, DecorationKind::Chip),
        notices: pushed.on(NOTICES_SURFACE, DecorationKind::Notice),
        composer_actions: composer_actions::resolve(&entries, &states),
        attachment_types: attachment_slots::declared(&entries),
        block_renderers: block_renderer_slots::declared(&drawing(slot, entries)),
    })
}

fn drawing(
    slot: &HostSlot,
    entries: Vec<EntryView>,
) -> Vec<EntryView> {
    let rows = slot.extensions.rows();
    let unable: BTreeSet<String> = rows
        .into_iter()
        .filter(|row| !can_draw(row))
        .map(|row| row.id)
        .collect();
    let offered = entries
        .into_iter()
        .filter(|entry| !unable.contains(&entry.id));
    offered.collect()
}

fn can_draw(row: &Row) -> bool {
    let approved = row
        .grants
        .iter()
        .all(|grant| grant.state != GrantState::NeedsApproval);
    let broken = matches!(
        row.state,
        RunState::Crashed | RunState::QueueFailed | RunState::NeedsNewerCrowbar
    );
    approved && !broken
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};

    use super::*;
    use crate::slots::SnapshotView;
    use crate::test_support::state;

    fn chip() -> Value {
        json!({
            "icon": "git-pull-request",
            "segments": [
                {"text": "+4", "tone": "positive", "mono": true},
                {"text": "-1", "tone": "negative"}
            ],
            "tooltip": "Review changes",
            "action": "git.openReview"
        })
    }

    fn entry(
        owner: &str,
        surface: &str,
        items: &[(&str, Value)],
    ) -> Value {
        let items: Vec<Value> = items
            .iter()
            .map(|(kind, data)| json!({"kind": kind, "data": data}))
            .collect();
        json!({"owner": owner, "targetKind": "thread", "targetId": "hc",
            "surface": surface, "items": items})
    }

    fn snapshot() -> SnapshotView {
        let notice = json!({"text": "Becoming a branch", "tone": "muted", "turnId": "u1"});
        let broken = json!({"segments": "broken"});
        let entries = [
            entry("git", CHIPS_SURFACE, &[("chip", chip()), ("chip", broken)]),
            entry("dw", NOTICES_SURFACE, &[("notice", notice)]),
            entry("dw", CHIPS_SURFACE, &[("badge", chip())]),
        ];
        serde_json::from_value(json!({"revision": 1, "entries": entries})).unwrap()
    }

    async fn pushed_state(git: &str) -> State {
        engine_state((git, "running", "approved")).await
    }

    async fn engine_state((desired, run, grant): (&str, &str, &str)) -> State {
        let (state, daemon) = state();
        let records = json!({
            "extensions": [{"id": "git", "desired": desired, "state": run, "version": "1"}],
            "safeMode": {"active": false, "blamed": []},
        });
        let grants = json!([{"extension": "git", "capability": "agents:start", "state": grant}]);
        let attachment = json!({"id": "diff", "title": "Diff", "open": "git.open-diff"});
        let renderer = json!({"lang": "diff", "entry": "ui/diff.html"});
        let stash = json!({"id": "git.stash", "surface": "composer.actions",
            "placement": "menu", "on": "always", "label": "Stash"});
        let git_entry = json!({"id": "git", "name": "Git", "attachmentTypes": [attachment],
            "blockRenderers": [renderer], "actions": [stash]});
        let contributions = json!({"extensions": [git_entry]});
        let answers = [
            ("/v1/extensions/contributions", contributions),
            ("/v1/extensions", records),
            ("/v1/permissions", grants),
            ("/v1/settings", json!([])),
        ];
        for (path, body) in answers {
            daemon.ok("GET", path, &body.to_string());
        }
        state.hosts[0]
            .extensions
            .connect()
            .await
            .expect("connected");
        state.hosts[0].slots.open_space("p");
        state.hosts[0].slots.load("p", snapshot());
        state
    }

    fn git_chip() -> Value {
        let mut chip = chip();
        chip["extensionId"] = json!("git");
        chip["segments"][1]["mono"] = json!(false);
        json!([chip])
    }

    fn dw_notice() -> Value {
        json!([{
            "extensionId": "dw", "text": "Becoming a branch", "tone": "muted", "turnId": "u1"
        }])
    }

    async fn seen(
        git: &str,
        thread: &str,
    ) -> Option<(Value, Value)> {
        let state = pushed_state(git).await;
        let slots = of(&state, thread)?;
        let chips = serde_json::to_value(&slots.chips).unwrap();
        Some((chips, serde_json::to_value(&slots.notices).unwrap()))
    }

    macro_rules! seen_cases {
        ($($name:ident: ($git:literal, $thread:literal) => $expected:expr;)*) => {$(
            #[tokio::test]
            async fn $name() {
                assert_eq!(seen($git, $thread).await, $expected);
            }
        )*};
    }

    seen_cases! {
        a_thread_gets_what_was_pushed_to_it_and_a_broken_item_is_skipped:
            ("enabled", "hc") => Some((git_chip(), dw_notice()));
        an_extension_that_is_off_shows_nothing_of_what_it_pushed:
            ("disabled", "hc") => Some((json!([]), dw_notice()));
        a_thread_nothing_was_pushed_to_gets_no_items:
            ("enabled", "t") => Some((json!([]), json!([])));
        an_unknown_thread_has_no_slots:
            ("enabled", "gone") => None;
    }

    async fn declared(git: &str) -> Value {
        let slots = of(&pushed_state(git).await, "hc").expect("slots");
        json!([
            slots.composer_actions,
            slots.attachment_types,
            slots.block_renderers
        ])
    }

    #[tokio::test]
    async fn what_an_enabled_extension_declares_reaches_its_threads_and_goes_when_it_is_off() {
        let on = declared("enabled").await;
        let counts: Vec<usize> = on
            .as_array()
            .unwrap()
            .iter()
            .map(|v| v.as_array().unwrap().len())
            .collect();
        assert_eq!(counts, [1, 1, 1]);
        assert_eq!(declared("disabled").await, json!([[], [], []]));
    }

    type Offer = (
        &'static str,
        (&'static str, &'static str, &'static str),
        usize,
    );

    const CASES: &[Offer] = &[
        (
            "running and approved",
            ("enabled", "running", "approved"),
            1,
        ),
        ("off", ("disabled", "off", "approved"), 0),
        ("not approved", ("enabled", "running", "needs-approval"), 0),
        ("crashed", ("enabled", "crashed", "approved"), 0),
        (
            "could not be queued",
            ("enabled", "queue-failed", "approved"),
            0,
        ),
        (
            "needs a newer Crowbar",
            ("enabled", "needs-newer-crowbar", "approved"),
            0,
        ),
    ];

    async fn offered_to_a_thread(engine: (&str, &str, &str)) -> [usize; 3] {
        let slots = of(&engine_state(engine).await, "hc").expect("slots");
        [
            slots.block_renderers.0.len(),
            slots.attachment_types.0.len(),
            slots.composer_actions.0.len(),
        ]
    }

    #[test]
    fn only_an_extension_that_can_draw_offers_its_block_renderers() {
        let runtime = tokio::runtime::Runtime::new().unwrap();
        let failed: Vec<&str> = CASES
            .iter()
            .filter(|(_, engine, drawn)| {
                let others = usize::from(engine.0 == "enabled");
                runtime.block_on(offered_to_a_thread(*engine)) != [*drawn, others, others]
            })
            .map(|(name, ..)| *name)
            .collect();
        assert!(failed.is_empty(), "failed cases: {failed:?}");
    }
}
