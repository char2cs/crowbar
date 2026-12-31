use settings::{Confirm, Line, Record, RecordAction, Tone};
use sidebar::{HostState, HostTone};

use crate::model::live::HostSlot;
use crate::model::live::LinkState;
use crate::model::live::State;

pub(crate) const REVOKE: &str = "revoke";
pub(crate) const RECONNECT: &str = "reconnect";
pub(crate) const REMOVE_ANYWAY: &str = "remove-anyway";
const THIS_COMPUTER: &str = "This computer";
const CLOUD: &str = "cloud";
const DESKTOP: &str = "desktop";

pub(crate) fn hosts(state: &State) -> Vec<Record> {
    state.hosts.iter().map(|slot| host(state, slot)).collect()
}

fn host(
    state: &State,
    slot: &HostSlot,
) -> Record {
    let record = Record::new(slot.spec.id.as_str(), slot.spec.name.as_str())
        .icon(slot.spec.endpoint.as_ref().map_or(DESKTOP, |_| CLOUD))
        .status(link_tone(slot.link))
        .line(address_line(slot));
    if slot.spec.endpoint.is_none() {
        return record;
    }
    let record = again(slot)
        .into_iter()
        .fold(record.renamable(), Record::held);
    match state.unrevoked.get(slot.spec.id.as_str()) {
        Some(why) => record.action(remove_anyway(slot, why)),
        None => record.action(revoke(slot)),
    }
}

fn again(slot: &HostSlot) -> Option<RecordAction> {
    let is_down = slot.link == LinkState::Down;
    is_down.then(|| RecordAction::text(RECONNECT, "Connect again"))
}

fn address_line(slot: &HostSlot) -> Line {
    let state = slot.link.host_state();
    let address = slot.spec.endpoint.as_deref().unwrap_or(THIS_COMPUTER);
    let text = match state {
        HostState::Up => address.to_owned(),
        _ => format!("{address} \u{b7} {}", state.label()),
    };
    if slot.spec.endpoint.is_none() {
        return Line::plain(text);
    }
    let tone = match state.tone() {
        HostTone::Offline => Tone::Error,
        HostTone::NeedsAttention => Tone::Warning,
        HostTone::Online | HostTone::Unsettled => Tone::Neutral,
    };
    Line::plain(text).mono().toned(tone)
}

fn revoke(slot: &HostSlot) -> RecordAction {
    let confirm = Confirm::new(
        format!("Revoke {}?", slot.spec.name),
        "To use it again you’ll need to run crowbar pair on it.",
        "Revoke",
    );
    RecordAction::new(REVOKE, "x", "Revoke this computer’s access to the host")
        .labelled("Revoke")
        .confirm(confirm)
}

fn remove_anyway(
    slot: &HostSlot,
    why: &str,
) -> RecordAction {
    let confirm = Confirm::new(
        format!("Remove {} anyway?", slot.spec.name),
        format!("{why} This computer forgets its key now, so nothing here can use it."),
        "Remove anyway",
    );
    RecordAction::new(
        REMOVE_ANYWAY,
        "x",
        "Remove the host from this app without revoking it",
    )
    .labelled("Remove anyway")
    .confirm(confirm)
}

fn link_tone(link: LinkState) -> Tone {
    match link {
        LinkState::Live => Tone::Success,
        LinkState::Connecting => Tone::Pending,
        LinkState::Down | LinkState::UpdateRequired | LinkState::Unpaired => Tone::Error,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn each_host_is_listed() {
        let (state, _) = state();
        let listed = hosts(&state);
        assert_eq!(listed.iter().map(Record::id).collect::<Vec<_>>(), ["local"]);
    }

    const REMOTE: Option<&str> = Some("box:3737");

    type HostRowCase = (
        Option<&'static str>,
        LinkState,
        (&'static str, &'static str, Tone),
    );

    const HOST_ROW_CASES: [HostRowCase; 5] = [
        (
            None,
            LinkState::Live,
            ("desktop", "This computer", Tone::Neutral),
        ),
        (
            None,
            LinkState::Down,
            ("desktop", "This computer \u{b7} Offline", Tone::Neutral),
        ),
        (
            REMOTE,
            LinkState::Live,
            ("cloud", "box:3737", Tone::Neutral),
        ),
        (
            REMOTE,
            LinkState::Connecting,
            ("cloud", "box:3737 \u{b7} Checking\u{2026}", Tone::Neutral),
        ),
        (
            REMOTE,
            LinkState::Down,
            ("cloud", "box:3737 \u{b7} Offline", Tone::Error),
        ),
    ];

    #[test]
    fn a_host_row_says_its_state_short_of_online_as_develop_does() {
        for (endpoint, link, want) in HOST_ROW_CASES {
            let (mut state, _) = state();
            state.hosts[0].spec.endpoint = endpoint.map(str::to_owned);
            state.hosts[0].link = link;
            let row = &hosts(&state)[0];
            let line = &row.lines()[0];
            assert_eq!(
                (row.icon_stem().unwrap_or(""), line.text(), line.tone()),
                want,
                "{endpoint:?} {link:?}"
            );
        }
    }

    #[test]
    fn a_paired_host_has_a_name_to_change_and_is_called_again_when_it_is_down() {
        type Case = (Option<&'static str>, LinkState, bool, usize);
        const CASES: &[Case] = &[
            (None, LinkState::Down, false, 0),
            (REMOTE, LinkState::Live, true, 0),
            (REMOTE, LinkState::Connecting, true, 0),
            (REMOTE, LinkState::UpdateRequired, true, 0),
            (REMOTE, LinkState::Down, true, 1),
        ];
        for &(endpoint, link, renamable, again) in CASES {
            let (mut state, _) = state();
            state.hosts[0].spec.endpoint = endpoint.map(str::to_owned);
            state.hosts[0].link = link;
            let row = &hosts(&state)[0];
            assert_eq!(row.is_renamable(), renamable, "{endpoint:?} {link:?}");
            assert_eq!(row.held_actions().len(), again, "{endpoint:?} {link:?}");
        }
    }
}
