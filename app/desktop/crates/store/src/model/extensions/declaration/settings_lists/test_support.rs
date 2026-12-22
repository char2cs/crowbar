#![cfg(test)]

use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::views::keychain::Keychain;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::runtime::lifecycle::state::desired::Desired;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

pub(super) fn row(
    id: &str,
    state: RunState,
) -> Row {
    Row {
        id: id.to_owned(),
        name: id.to_uppercase(),
        version: "1.0.0".to_owned(),
        author: "Crowbar".to_owned(),
        desired: Desired::Enabled,
        state,
        last_error: None,
        unreviewed: false,
        update_waiting: false,
        grants: Vec::new(),
        keychain: Keychain::Unneeded,
    }
}

pub(super) fn grant(
    capability: &str,
    state: GrantState,
    basis: &str,
) -> GrantView {
    GrantView {
        extension: "dw".to_owned(),
        capability: capability.to_owned(),
        state,
        basis: basis.to_owned(),
        decided_at: None,
    }
}
