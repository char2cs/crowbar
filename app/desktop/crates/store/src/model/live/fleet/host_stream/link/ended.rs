use crate::model::live::held::LinkState;

pub(crate) enum Ended {
    Dropped,
    Stopped,
    UpdateRequired,
    Unpaired,
}

impl Ended {
    pub(crate) fn by(error: &daemonapi::Error) -> Self {
        if error.update_required() {
            return Self::UpdateRequired;
        }
        if error.pairing_ended() {
            return Self::Unpaired;
        }
        Self::Dropped
    }

    pub(crate) fn link(&self) -> LinkState {
        match self {
            Self::UpdateRequired => LinkState::UpdateRequired,
            Self::Unpaired => LinkState::Unpaired,
            Self::Dropped | Self::Stopped => LinkState::Down,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn what_a_person_can_mend_is_told_apart_from_a_plain_drop() {
        let cases = [
            (Ended::Dropped, LinkState::Down),
            (Ended::Stopped, LinkState::Down),
            (Ended::UpdateRequired, LinkState::UpdateRequired),
            (Ended::Unpaired, LinkState::Unpaired),
        ];
        for (ended, link) in cases {
            assert_eq!(ended.link(), link);
        }
    }
}
