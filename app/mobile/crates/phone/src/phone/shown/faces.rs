use gpui::{Div, Stateful};
use sidebar::Host;
use sidebarview::RailFace;
use stageview::RailFaces;
use ui::{IconName, Palette, Pose};

#[derive(Debug, Clone, Copy)]
pub enum Faces {
    Desktop,
}

impl RailFaces for Faces {
    fn host(
        &self,
        host: &Host,
        chosen: Pose,
        palette: &Palette,
    ) -> Stateful<Div> {
        RailFace::new(palette).host(host, chosen)
    }

    fn button(
        &self,
        id: &'static str,
        face: (IconName, &'static str),
        palette: &Palette,
    ) -> Stateful<Div> {
        RailFace::new(palette).button(id, face)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[gpui::test]
    fn a_host_looks_as_it_does_on_the_desktop(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.press("hosts-threads-0");
        let hosts = ["rail-host-local", "rail-host-devbox"];
        let tops = hosts.map(|host| opened.window.debug_bounds(host).expect(host).top());
        assert!(tops[0] < tops[1], "{tops:?}");
    }
}
