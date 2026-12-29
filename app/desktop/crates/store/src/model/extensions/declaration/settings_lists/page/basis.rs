use std::collections::BTreeMap;

use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::store::pair::pairing::local_dates::day;

const INSTALL: &str = "install";

pub(super) fn is_approved(grant: &GrantView) -> bool {
    grant.state == GrantState::Approved
}

pub(super) fn basis(grant: &GrantView) -> Option<String> {
    if grant.basis == INSTALL {
        return Some("Approved when Crowbar was installed".to_owned());
    }
    let when = day(grant.decided_at.as_deref()?)?;
    Some(format!("Approved {when}"))
}

pub(super) fn usual_basis(grants: &[GrantView]) -> Option<String> {
    let approved: Vec<Option<String>> = grants
        .iter()
        .filter(|grant| is_approved(grant))
        .map(basis)
        .collect();
    let mut counted: BTreeMap<&str, usize> = BTreeMap::new();
    for basis in approved.iter().flatten() {
        *counted.entry(basis).or_default() += 1;
    }
    let (usual, times) = counted.into_iter().max_by_key(|(_, times)| *times)?;
    (times + times > approved.len()).then(|| usual.to_owned())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::{decided, grant};

    const DEC_1: &str = "2026-12-01T12:00:00Z";
    const INSTALLED: &str = "Approved when Crowbar was installed";

    #[test]
    fn an_approval_is_told_by_the_install_or_its_day_and_otherwise_not_at_all() {
        let cases = [
            (grant("mcp", GrantState::Approved, INSTALL), Some(INSTALLED)),
            (decided("mcp", DEC_1), Some("Approved Dec 1, 2026")),
            (decided("mcp", "garbled"), None),
            (grant("mcp", GrantState::Approved, "turn-on"), None),
        ];
        for (grant, expected) in cases {
            assert_eq!(basis(&grant).as_deref(), expected, "{grant:?}");
        }
    }

    #[test]
    fn the_usual_basis_is_the_one_more_than_half_of_the_approved_share() {
        let installed = || grant("mcp", GrantState::Approved, INSTALL);
        let missing = || grant("net", GrantState::NeedsApproval, "");
        let cases = [
            (vec![], None),
            (vec![missing()], None),
            (vec![installed(), missing()], Some(INSTALLED)),
            (
                vec![installed(), installed(), decided("a", DEC_1)],
                Some(INSTALLED),
            ),
            (vec![installed(), decided("a", DEC_1)], None),
        ];
        for (grants, expected) in cases {
            assert_eq!(usual_basis(&grants).as_deref(), expected, "{grants:?}");
        }
    }
}
