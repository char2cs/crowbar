pub(crate) mod computer;
pub(crate) mod connected;
pub(crate) mod errand;
pub(crate) mod introduction;
pub(crate) mod pairing;
pub(crate) mod trouble;

use transport::Error;

use crate::meeting::computer::Computer;
use crate::meeting::errand::Errand;
use crate::meeting::introduction::Introduction;
use crate::meeting::trouble::Trouble;

#[derive(Debug, Default)]
pub(crate) struct Meeting {
    pub(crate) computer: Option<Computer>,
    pub(crate) trouble: Option<Trouble>,
    pub(crate) errand: Option<Errand>,
    pub(crate) spent: Option<String>,
}

impl Meeting {
    pub(crate) fn is_busy(&self) -> bool {
        self.errand.is_some()
    }

    pub(crate) fn begin(
        &mut self,
        errand: Errand,
    ) {
        self.trouble = None;
        self.errand = Some(errand);
    }

    pub(crate) fn fail(
        &mut self,
        trouble: Trouble,
    ) {
        self.errand = None;
        self.trouble = Some(trouble);
    }

    pub(crate) fn trouble_from(
        &self,
        error: &Error,
    ) -> Trouble {
        let met = self.computer.as_ref().map(|met| &met.introduction);
        match (met, Trouble::of(error)) {
            (Some(Introduction::Scanned(_) | Introduction::Sent(_)), Trouble::CodeRefused) => {
                Trouble::LinkSpent
            },
            (_, trouble) => trouble,
        }
    }

    pub(crate) fn calm_down(&mut self) {
        self.errand = None;
        self.trouble = None;
    }

    pub(crate) fn part(&mut self) {
        self.calm_down();
        self.computer = None;
        self.spent = None;
    }

    pub(crate) fn name(&self) -> String {
        let computer = self.computer.as_ref();
        computer.map_or_else(String::new, |met| met.name.clone())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_computer_that_is_parted_from_leaves_no_trouble_behind() {
        let introduction = Introduction::Address {
            endpoint: "studio-mac.local:3737".into(),
            fingerprint: String::new(),
        };
        let mut meeting = Meeting {
            computer: Some(Computer::known_by(introduction)),
            ..Meeting::default()
        };
        meeting.fail(Trouble::Silent);
        assert_eq!(meeting.name(), "studio-mac.local");
        meeting.part();
        assert_eq!(meeting.name(), "");
        assert!(meeting.trouble.is_none() && !meeting.is_busy());
    }
}
