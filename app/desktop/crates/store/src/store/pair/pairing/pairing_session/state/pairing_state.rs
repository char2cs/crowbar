use crate::store::pair::pairing::pairing_session::state::pairing_pending::PairingPending;
use crate::store::pair::pairing::pairing_session::state::pairing_stage::PairingStage;

#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct PairingState {
    pub stage: PairingStage,
    pub pending: PairingPending,
    pub fingerprint: String,
    pub error: Option<String>,
    pub notice: Option<String>,
}
