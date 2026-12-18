use serde::{Deserialize, Serialize};

use crate::color::color_dot::DotSet;
use crate::paint::texture::Texture;

pub(crate) const MIN_OPACITY: f64 = 0.25;
pub(crate) const MAX_OPACITY: f64 = 0.8;
const DEFAULT_OPACITY: f64 = 0.5;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct SpaceTheme {
    field: DotSet,
    opacity: f64,
    texture: Texture,
}

impl Default for SpaceTheme {
    fn default() -> Self {
        Self {
            field: DotSet::default(),
            opacity: DEFAULT_OPACITY,
            texture: Texture::default(),
        }
    }
}

impl SpaceTheme {
    pub fn field(&self) -> &DotSet {
        &self.field
    }

    pub fn field_mut(&mut self) -> &mut DotSet {
        &mut self.field
    }

    pub fn opacity(&self) -> f64 {
        self.opacity
    }

    pub fn texture(&self) -> Texture {
        self.texture
    }

    pub fn texture_mut(&mut self) -> &mut Texture {
        &mut self.texture
    }

    pub fn set_opacity(
        &mut self,
        opacity: f64,
    ) {
        self.opacity = opacity.clamp(MIN_OPACITY, MAX_OPACITY);
    }

    pub fn color_count(&self) -> usize {
        self.field.dots().len()
    }

    #[must_use]
    pub fn sanitized(mut self) -> Self {
        self.field = self.field.sanitized();
        self.texture = self.texture.sanitized();
        self.set_opacity(self.opacity);
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::color::color_dot::Point;
    use crate::paint::texture::{TextureKind, Turn};

    #[test]
    fn a_new_space_has_no_colours_half_strength_and_still_grain() {
        let theme = SpaceTheme::default();
        assert!(theme.field().dots().is_empty(), "{theme:?}");
        assert!((theme.opacity() - 0.5).abs() < 1e-9, "{theme:?}");
        assert_eq!(
            (theme.texture().kind(), theme.texture().value()),
            (TextureKind::Grain, 0.0),
            "texture"
        );
    }

    #[test]
    fn the_opacity_stays_in_the_slider_range() {
        const CASES: &[(f64, f64)] = &[
            (0.0, 0.25),
            (0.25, 0.25),
            (0.6, 0.6),
            (0.8, 0.8),
            (9.0, 0.8),
        ];
        for &(asked, kept) in CASES {
            let mut theme = SpaceTheme::default();
            theme.set_opacity(asked);
            assert!((theme.opacity() - kept).abs() < 1e-9, "{asked}: {theme:?}");
        }
    }

    #[test]
    fn a_theme_survives_its_stored_form() {
        let mut theme = SpaceTheme::default();
        theme.field_mut().place(Point::new(300.0, 171.0));
        theme.field_mut().add();
        theme.set_opacity(0.7);
        theme.texture_mut().cycle(Turn::Next);
        let stored = serde_json::to_string(&theme).expect("stored");
        let read: SpaceTheme = serde_json::from_str(&stored).expect("read");
        assert_eq!(read, theme, "{stored}");
    }

    #[test]
    fn a_stored_custom_colour_list_is_not_a_colour() {
        let stored = r##"{"custom":["#111111"],"opacity":0.7}"##;
        let theme: SpaceTheme = serde_json::from_str(stored).expect("read");
        assert_eq!(theme.color_count(), 0, "{theme:?}");
        assert!((theme.opacity() - 0.7).abs() < 1e-9, "{theme:?}");
    }

    #[test]
    fn sanitizing_drops_extra_dots_and_pulls_values_into_range() {
        let dot = r#"{"at":{"x":1.0,"y":2.0},"color":[1,2,3]}"#;
        let stored = format!(
            r#"{{"field":{{"dots":[{dot},{dot},{dot},{dot},{dot}]}},"opacity":9.0,"texture":{{"kind":"sand","step":200}}}}"#
        );
        let read: SpaceTheme = serde_json::from_str(&stored).expect("read");
        let theme = read.sanitized();
        assert_eq!(theme.field().dots().len(), 3, "{theme:?}");
        assert!((theme.opacity() - 0.8).abs() < 1e-9, "{theme:?}");
        assert_eq!(
            (theme.texture().kind(), theme.texture().value()),
            (TextureKind::Sand, 0.9375),
            "texture"
        );
    }
}
