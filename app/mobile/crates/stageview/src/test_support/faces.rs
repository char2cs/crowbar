use gpui::{
    Div, InteractiveElement as _, ParentElement as _, Pixels, Stateful, Styled as _, div, px,
};
use sidebar::Host;
use ui::{IconName, Palette, Pose};

use crate::rail::rail_faces::RailFaces;

const LOW: f32 = 20.0;

pub(crate) struct Faces {
    height: Pixels,
}

impl Default for Faces {
    fn default() -> Self {
        Self { height: px(LOW) }
    }
}

impl Faces {
    fn face(
        &self,
        id: String,
    ) -> Stateful<Div> {
        let selector = id.clone();
        div()
            .id(gpui::SharedString::from(id))
            .debug_selector(move || selector)
            .min_h(self.height)
    }
}

impl RailFaces for Faces {
    fn host(
        &self,
        host: &Host,
        chosen: Pose,
        _: &Palette,
    ) -> Stateful<Div> {
        let mark = div().debug_selector(move || format!("{chosen:?}"));
        self.face(host.id.as_str().to_owned()).child(mark)
    }

    fn button(
        &self,
        id: &'static str,
        _: (IconName, &'static str),
        _: &Palette,
    ) -> Stateful<Div> {
        self.face(id.to_owned())
    }
}
