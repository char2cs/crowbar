use crate::ide::swipe::gesture::claim::Claim;

pub(super) enum Ruling {
    Waiting,
    Passed,
    Claimed(Claim),
}
