use crate::ide::swipe::gesture::gate::claim::Claim;

pub(crate) enum Ruling {
    Waiting,
    Passed,
    Claimed(Claim),
}
