pub(in crate::session::switcher) mod icon_target;

use crate::session::switcher::scope::requests::icon_target::IconTarget;

pub trait Requests {
    fn icon_busy(
        &self,
        target: &IconTarget,
    ) -> bool;

    fn adding(
        &self,
        folder: &str,
    ) -> bool;
}
