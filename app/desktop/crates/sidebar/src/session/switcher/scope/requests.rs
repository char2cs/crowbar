use crate::session::switcher::scope::icon_target::IconTarget;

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
