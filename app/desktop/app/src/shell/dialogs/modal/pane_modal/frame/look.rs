use gpui::{BoxShadow, Hsla, point, px, rgba};

pub(super) const RADIUS: f32 = 14.0;
pub(super) const SCRIM: u32 = 0x0000_004d;
const SHADOW: u32 = 0x0000_00b3;
const SHADOW_DROP: f32 = 30.0;
const SHADOW_BLUR: f32 = 140.0;
const SHADOW_SPREAD: f32 = -15.0;

pub(super) fn shadows(ring: Hsla) -> Vec<BoxShadow> {
    let drop = BoxShadow {
        color: rgba(SHADOW).into(),
        offset: point(px(0.0), px(SHADOW_DROP)),
        blur_radius: px(SHADOW_BLUR),
        spread_radius: px(SHADOW_SPREAD),
        inset: false,
    };
    let ring = BoxShadow {
        color: ring,
        offset: point(px(0.0), px(0.0)),
        blur_radius: px(0.0),
        spread_radius: ui::stroke::HAIRLINE,
        inset: false,
    };
    vec![drop, ring]
}

pub(super) fn body_corners() -> webview::Corners {
    let radius = f64::from(RADIUS);
    webview::Corners {
        top_left: 0.0,
        top_right: 0.0,
        bottom_right: radius,
        bottom_left: radius,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_page_is_rounded_only_where_the_card_is_below_the_header() {
        let corners = body_corners();
        assert_eq!((corners.top_left, corners.top_right), (0.0, 0.0));
        assert_eq!(corners.bottom_left, f64::from(RADIUS));
        assert_eq!(corners.bottom_right, f64::from(RADIUS));
    }

    #[test]
    fn a_card_has_its_drop_shadow_and_a_ring_in_the_given_colour() {
        let ring = gpui::hsla(0.5, 0.5, 0.5, 1.0);
        let layers = shadows(ring);
        assert_eq!(layers.len(), 2);
        assert_eq!(layers[1].color, ring);
    }
}
