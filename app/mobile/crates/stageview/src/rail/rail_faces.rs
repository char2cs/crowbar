use gpui::{Div, Stateful};
use sidebar::Host;
use ui::{IconName, Palette, Pose};

pub trait RailFaces {
    fn host(
        &self,
        host: &Host,
        chosen: Pose,
        palette: &Palette,
    ) -> Stateful<Div>;

    fn button(
        &self,
        id: &'static str,
        face: (IconName, &'static str),
        palette: &Palette,
    ) -> Stateful<Div>;
}
