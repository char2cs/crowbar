use webview::{Handle, KeyboardMotion, Placement, Result, Touches, Visibility};

pub trait WebFrame {
    fn place(
        &self,
        placement: Placement,
    ) -> Result<()>;

    fn place_with_keyboard(
        &self,
        placement: Placement,
        motion: KeyboardMotion,
    ) -> Result<()>;

    fn darken(
        &self,
        shade: f32,
    ) -> Result<()>;

    fn set_touches(
        &self,
        touches: Touches,
    ) -> Result<()>;

    fn set_visibility(
        &self,
        visibility: Visibility,
    ) -> Result<()>;
}

impl WebFrame for Handle {
    fn place(
        &self,
        placement: Placement,
    ) -> Result<()> {
        Self::place(self, placement)
    }

    fn place_with_keyboard(
        &self,
        placement: Placement,
        motion: KeyboardMotion,
    ) -> Result<()> {
        Self::place_with_keyboard(self, placement, motion)
    }

    fn darken(
        &self,
        shade: f32,
    ) -> Result<()> {
        Self::darken(self, shade)
    }

    fn set_touches(
        &self,
        touches: Touches,
    ) -> Result<()> {
        Self::set_touches(self, touches)
    }

    fn set_visibility(
        &self,
        visibility: Visibility,
    ) -> Result<()> {
        Self::set_visibility(self, visibility)
    }
}

#[cfg(test)]
mod tests {
    use webview::{Bounds, Call};

    use super::*;
    use crate::test_support::web::web;

    const MOTION: KeyboardMotion = KeyboardMotion {
        seconds: 0.25,
        curve: 7,
    };

    #[test]
    fn each_wish_reaches_the_page() {
        type Wish = fn(&dyn WebFrame, Placement) -> Result<()>;
        type Heard = fn(&Call) -> bool;
        const WISHES: [(Wish, Heard); 5] = [
            (
                |frame, placement| frame.place(placement),
                |call| matches!(call, Call::Place { .. }),
            ),
            (
                |frame, placement| frame.place_with_keyboard(placement, MOTION),
                |call| matches!(call, Call::PlaceWithKeyboard { .. }),
            ),
            (
                |frame, _| frame.darken(0.2),
                |call| matches!(call, Call::Darken { .. }),
            ),
            (
                |frame, _| frame.set_touches(Touches::LetThrough),
                |call| matches!(call, Call::SetTouches { .. }),
            ),
            (
                |frame, _| frame.set_visibility(Visibility::Covered),
                |call| matches!(call, Call::SetVisibility { .. }),
            ),
        ];
        let bounds = Bounds {
            x: 0.0,
            y: 0.0,
            width: 1.0,
            height: 1.0,
        };
        for (wish, is_heard) in WISHES {
            let web = web();
            wish(&*web.frame, Placement::whole(bounds)).unwrap();
            assert!(web.mock.calls().last().is_some_and(is_heard));
        }
    }
}
