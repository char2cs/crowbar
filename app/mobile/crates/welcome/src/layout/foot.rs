use crate::layout::block::Place;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) enum Foot {
    FromTop(Place),
    FromBottom(Place, f32),
}

impl Foot {
    pub(crate) fn place(self) -> Place {
        match self {
            Self::FromTop(place) | Self::FromBottom(place, _) => place,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_has_one_place_wherever_it_hangs() {
        const PLACE: Place = (28.0, 706.0, 346.0);
        for foot in [Foot::FromTop(PLACE), Foot::FromBottom(PLACE, 50.0)] {
            assert_eq!(foot.place(), PLACE, "{foot:?}");
        }
    }
}
