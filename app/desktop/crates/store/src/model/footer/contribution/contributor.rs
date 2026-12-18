use crate::footer::contribution::contributor_state::ContributorState;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Contributor {
    pub extension: String,
    pub state: ContributorState,
}
