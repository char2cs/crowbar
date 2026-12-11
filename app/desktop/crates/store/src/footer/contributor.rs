use crate::footer::contributor_state::ContributorState;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Contributor {
    pub extension: String,
    pub state: ContributorState,
}
