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
        RailFace::new(palette).with_whole_names().host(host, chosen)
    }

    fn button(
        &self,
        id: &'static str,
        face: (IconName, &'static str),
        palette: &Palette,
    ) -> Stateful<Div> {
        RailFace::new(palette).with_whole_names().button(id, face)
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
        opened.open_the_hosts();
        let hosts = ["rail-host-local", "rail-host-devbox"];
        let tops = hosts.map(|host| opened.window.debug_bounds(host).expect(host).top());
        assert!(tops[0] < tops[1], "{tops:?}");
    }

    #[gpui::test]
    fn the_names_grow_no_further_than_the_narrow_strip_allows(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.open_the_hosts();
        let heights = [1.0, 1.2, 2.0, 3.0].map(|scale| {
            opened.tell(&format!(
                r#"{{"kind":"surroundings","safeArea":{{"top":0,"left":0,"bottom":0,"right":0}},"dark":false,"textScale":{scale},"traits":[]}}"#
            ));
            let host = opened.window.debug_bounds("rail-host-local");
            host.expect("a host").size.height
        });
        assert!(heights[0] < heights[1], "{heights:?}");
        assert_eq!(heights[2], heights[3]);
    }
}
