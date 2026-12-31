use sheet::Request;

use crate::view::camera::access::Access;

#[derive(Debug, Default)]
pub(crate) struct Filming {
    access: Access,
    shown: Option<Request>,
    is_away: bool,
}

impl Filming {
    pub(crate) fn is_refused(&self) -> bool {
        matches!(self.access, Access::Refused | Access::Doubted)
    }

    pub(crate) fn was_asked(&self) -> bool {
        matches!(self.access, Access::Asked | Access::AskedAgain)
    }

    pub(crate) fn is_shut(&self) -> bool {
        self.is_away || self.access == Access::Refused
    }

    pub(crate) fn was_asked_again(&self) -> bool {
        self.access == Access::AskedAgain
    }

    pub(crate) fn refuse(&mut self) {
        self.access = Access::Refused;
    }

    pub(crate) fn leave(&mut self) {
        self.is_away = true;
    }

    pub(crate) fn come_back(&mut self) {
        self.is_away = false;
        if self.access == Access::Refused {
            self.access = Access::Doubted;
        }
    }

    pub(crate) fn turn_to(
        &mut self,
        wanted: Option<Request>,
    ) -> Option<Request> {
        if wanted == self.shown {
            return None;
        }
        if wanted.is_some() {
            self.access = self.access.once_asked();
        }
        self.shown.clone_from(&wanted);
        Some(wanted.unwrap_or(Request::CloseCamera))
    }
}

#[cfg(test)]
mod tests {
    use sheet::Frame;

    use super::*;
    use crate::view::camera::ink::ink;

    const PLACE: Frame = Frame {
        x: 16.0,
        y: 116.0,
        width: 370.0,
        height: 404.0,
    };

    #[test]
    fn only_a_change_is_told() {
        let camera = Request::Camera {
            frame: PLACE,
            target: PLACE,
            corner: 44.0,
            ink: ink(0.0),
        };
        let mut filming = Filming::default();
        assert_eq!(filming.turn_to(None), None, "it was not on");
        assert!(!filming.was_asked());
        assert_eq!(filming.turn_to(Some(camera.clone())), Some(camera.clone()));
        assert_eq!(filming.turn_to(Some(camera)), None);
        assert!(filming.was_asked());
        assert_eq!(filming.turn_to(None), Some(Request::CloseCamera));
    }
}
