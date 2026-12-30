use crate::model::live::PairingRequest;
use crate::store::pair::pairing::pairing_session::state::pairing_pending::PairingPending;
use crate::store::pair::pairing::pairing_session::state::pairing_stage::PairingStage;
use crate::store::pair::pairing::pairing_session::state::pairing_state::PairingState;
use crate::store::pair::pairing::pairing_session::text::host_id_text::new_host_id;

#[derive(Debug, Default)]
pub(crate) struct Held {
    pub(crate) state: PairingState,
    pub(crate) host_id: String,
    pub(crate) dialed: String,
    pub(crate) name: String,
}

const CODE_DIGITS: usize = 6;

impl Held {
    pub(crate) fn code_shaped(code: &str) -> bool {
        code.len() == CODE_DIGITS && code.bytes().all(|byte| byte.is_ascii_digit())
    }

    pub(crate) fn step_back(&mut self) {
        let idle = self.state.pending == PairingPending::Idle;
        self.state.error = None;
        self.state.notice = None;
        self.state.stage = match self.state.stage {
            PairingStage::Code if idle => PairingStage::Fingerprint,
            PairingStage::Fingerprint if idle => PairingStage::Address,
            other => other,
        };
    }

    pub(crate) fn begin(
        &mut self,
        pending: PairingPending,
    ) -> bool {
        let idle = self.state.pending == PairingPending::Idle;
        if idle {
            self.state.pending = pending;
            self.state.error = None;
        }
        idle
    }

    pub(crate) fn enter_code(&mut self) -> Option<(String, String)> {
        if self.state.stage != PairingStage::Fingerprint {
            return None;
        }
        self.state.stage = PairingStage::Code;
        self.state.error = None;
        Some((self.dialed.clone(), self.state.fingerprint.clone()))
    }

    pub(crate) fn turn_away(
        &mut self,
        endpoint: &str,
        words: String,
    ) {
        let asked = self.dialed == endpoint;
        let entering = self.state.stage == PairingStage::Code;
        let idle = self.state.pending == PairingPending::Idle;
        let unanswered = idle && self.state.error.is_none();
        let waiting = asked && entering;
        if waiting && unanswered {
            self.state.error = Some(words);
        }
    }

    pub(crate) fn confirm_next(
        &mut self,
        name: &str,
        endpoint: &str,
        fingerprint: String,
    ) {
        self.host_id = new_host_id(name);
        endpoint.clone_into(&mut self.dialed);
        name.clone_into(&mut self.name);
        self.state.fingerprint = fingerprint;
        self.state.stage = PairingStage::Fingerprint;
    }

    pub(crate) fn request(
        &self,
        code: &str,
    ) -> PairingRequest {
        PairingRequest {
            host_id: self.host_id.clone(),
            endpoint: self.dialed.clone(),
            fingerprint: self.state.fingerprint.clone(),
            code: code.to_owned(),
            name: self.name.clone(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_probe_is_held_until_the_next_confirm_and_a_request_carries_it() {
        let mut held = Held::default();
        assert!(held.begin(PairingPending::Probing));
        assert!(!held.begin(PairingPending::Probing));
        held.confirm_next("Lab", "box:3737", "ff".to_owned());
        let asked = held.enter_code();
        assert_eq!(asked, Some(("box:3737".to_owned(), "ff".to_owned())));
        assert_eq!(held.state.stage, PairingStage::Code);
        held.state.pending = PairingPending::Idle;
        let request = held.request("123456");
        assert_eq!(
            (
                request.endpoint.as_str(),
                request.name.as_str(),
                request.code.as_str()
            ),
            ("box:3737", "Lab", "123456")
        );
        assert_eq!(request.host_id, held.host_id);
        held.state.pending = PairingPending::Idle;
        held.step_back();
        assert_eq!(held.state.stage, PairingStage::Fingerprint);
        assert!(Held::code_shaped("123456") && !Held::code_shaped("12345a"));
    }

    #[test]
    fn only_the_waiting_code_step_of_the_asked_host_takes_its_refusal() {
        let mut held = Held::default();
        held.confirm_next("Lab", "box:3737", "ff".to_owned());
        held.enter_code();
        held.turn_away("other:1", "no".to_owned());
        assert_eq!(held.state.error, None, "another host's answer");
        held.turn_away("box:3737", "old".to_owned());
        held.turn_away("box:3737", "late".to_owned());
        assert_eq!(
            held.state.error.as_deref(),
            Some("old"),
            "what already answered stays"
        );
    }
}
