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

fn whereabouts(slot: &HostSlot) -> String {
    let name = slot.spec.name.as_str();
    let address = slot.spec.endpoint.as_deref();
    let address = address.filter(|address| *address != name);
    address.map_or_else(|| name.to_owned(), |address| format!("{name} ({address})"))
}

fn revoke(slot: &HostSlot) -> RecordAction {
    let confirm = Confirm::new(
        format!("Revoke {}?", whereabouts(slot)),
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
        format!("Remove {} anyway?", whereabouts(slot)),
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

    type Asked = [&'static str; 3];
    type AskedCase = (&'static str, Option<&'static str>, Asked);

    const TO_REVOKE: [&str; 2] = [
        "To use it again you’ll need to run crowbar pair on it.",
        "Revoke",
    ];
    const TO_REMOVE: [&str; 2] = [
        "Refused. This computer forgets its key now, so nothing here can use it.",
        "Remove anyway",
    ];

    const ASKED: [AskedCase; 4] = [
        (
            "Mac",
            None,
            ["Revoke Mac (box:3737)?", TO_REVOKE[0], TO_REVOKE[1]],
        ),
        (
            "Mac",
            Some("Refused."),
            ["Remove Mac (box:3737) anyway?", TO_REMOVE[0], TO_REMOVE[1]],
        ),
        (
            "box:3737",
            None,
            ["Revoke box:3737?", TO_REVOKE[0], TO_REVOKE[1]],
        ),
        (
            "box:3737",
            Some("Refused."),
            ["Remove box:3737 anyway?", TO_REMOVE[0], TO_REMOVE[1]],
        ),
    ];

    #[test]
    fn a_question_about_a_host_says_where_it_is() {
        for (name, refused, [title, body, button]) in ASKED {
            let (mut state, _) = state();
            state.hosts[0].spec.endpoint = REMOTE.map(str::to_owned);
            state.hosts[0].spec.name = name.to_owned();
            let refused = refused.map(|why| ("local".to_owned(), why.to_owned()));
            state.unrevoked.extend(refused);
            let row = &hosts(&state)[0];
            let asked = row.offered_action().and_then(RecordAction::confirmation);
            assert_eq!(asked, Some(&Confirm::new(title, body, button)));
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
