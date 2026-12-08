use crate::live::held::LinkState;

pub(crate) enum Ended {
    Dropped,
    Stopped,
    UpdateRequired,
}

impl Ended {
    pub(crate) fn link(&self) -> LinkState {
        match self {
            Self::UpdateRequired => LinkState::UpdateRequired,
            Self::Dropped | Self::Stopped => LinkState::Down,
        }
    }
}
