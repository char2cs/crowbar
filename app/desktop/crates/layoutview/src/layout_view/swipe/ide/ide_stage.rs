use layout::IdeDrawn;

use crate::layout_view::swipe::ide::ide_geometry::IdeGeometry;
use crate::layout_view::swipe::ide::ide_glide::IdeGlide;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) enum IdeStage {
    Held(IdeDrawn),
    Gliding(IdeGlide),
}

impl IdeStage {
    pub(crate) fn drawn(
        &self,
        geometry: &IdeGeometry,
    ) -> IdeDrawn {
        match self {
            Self::Held(drawn) => *drawn,
            Self::Gliding(glide) => glide.drawn(geometry),
        }
    }
}

#[cfg(test)]
mod tests {
    use layout::{Edge, IdeStop, Rect};

    use super::*;

    const AREA: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 900.0,
        height: 600.0,
    };

    #[test]
    fn a_held_stage_draws_what_it_holds_whatever_the_model_says() {
        let geometry = IdeGeometry {
            area: AREA,
            share: 0.5,
            edge: Edge::Left,
            stop: IdeStop::Full,
        };
        let drawn = IdeDrawn {
            frame: geometry.frame(IdeStop::Dock(Edge::Left)),
            point: None,
            leaving: None,
        };
        assert_eq!(IdeStage::Held(drawn).drawn(&geometry), drawn);
    }
}
