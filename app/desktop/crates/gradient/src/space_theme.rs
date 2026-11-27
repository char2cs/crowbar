mod custom_color;
mod stored_color;

pub use custom_color::CustomColor;
use stored_color::StoredColor;

use serde::{Deserialize, Serialize};

use crate::color_dot::DotSet;
use crate::texture::Texture;

pub(crate) const MIN_OPACITY: f64 = 0.25;
pub(crate) const MAX_OPACITY: f64 = 0.8;
const DEFAULT_OPACITY: f64 = 0.5;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct SpaceTheme {
    field: DotSet,
    #[serde(deserialize_with = "StoredColor::readable")]
    custom: Vec<CustomColor>,
    opacity: f64,
    texture: Texture,
}

impl Default for SpaceTheme {
    fn default() -> Self {
        Self {
            field: DotSet::default(),
            custom: Vec::new(),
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

    pub fn custom(&self) -> &[CustomColor] {
        &self.custom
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

    pub fn add_custom(
        &mut self,
        color: CustomColor,
    ) {
        self.custom.insert(0, color);
    }

    pub fn remove_custom(
        &mut self,
        index: usize,
    ) {
        if index < self.custom.len() {
            self.custom.remove(index);
        }
    }

    pub fn set_opacity(
        &mut self,
        opacity: f64,
    ) {
        self.opacity = opacity.clamp(MIN_OPACITY, MAX_OPACITY);
    }

    pub fn color_count(&self) -> usize {
        self.field.dots().len() + self.custom.len()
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
    use crate::color_dot::Point;
    use crate::texture::{TextureKind, Turn};

    fn custom(value: &str) -> CustomColor {
        CustomColor::parse(value, 1.0).expect("a hex colour")
    }

    #[test]
    fn a_new_space_has_no_colours_half_strength_and_still_grain() {
        let theme = SpaceTheme::default();
        assert!(
            theme.field().dots().is_empty() && theme.custom().is_empty(),
            "{theme:?}"
        );
        assert!((theme.opacity() - 0.5).abs() < 1e-9, "{theme:?}");
        assert_eq!(
            (theme.texture().kind(), theme.texture().value()),
            (TextureKind::Grain, 0.0),
            "texture"
        );
    }

    #[test]
    fn custom_colours_lead_with_the_newest_and_count_with_the_dots() {
        let mut theme = SpaceTheme::default();
        theme.field_mut().place(Point::new(300.0, 171.0));
        theme.add_custom(custom("#111111"));
        theme.add_custom(custom("#222222"));
        let labels: Vec<&str> = theme.custom().iter().map(CustomColor::label).collect();
        assert_eq!(
            (labels, theme.color_count()),
            (vec!["#222222", "#111111"], 3),
            "added"
        );
        theme.remove_custom(7);
        theme.remove_custom(0);
        let labels: Vec<&str> = theme.custom().iter().map(CustomColor::label).collect();
        assert_eq!(
            (labels, theme.color_count()),
            (vec!["#111111"], 2),
            "removed"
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
        theme.add_custom(CustomColor::parse("#ff0000", 0.5).expect("a hex colour"));
        theme.set_opacity(0.7);
        theme.texture_mut().cycle(Turn::Next);
        let stored = serde_json::to_string(&theme).expect("stored");
        let read: SpaceTheme = serde_json::from_str(&stored).expect("read");
        assert_eq!(read, theme, "{stored}");
    }

    #[test]
    fn an_unreadable_custom_colour_is_skipped_and_the_rest_is_kept() {
        let dot = r#"{"at":{"x":1.0,"y":2.0},"color":[1,2,3]}"#;
        let stored = format!(
            r##"{{"field":{{"dots":[{dot}]}},"custom":["#111111","red",null,7,"#222222"]}}"##
        );
        let theme: SpaceTheme = serde_json::from_str(&stored).expect("read");
        let labels: Vec<&str> = theme.custom().iter().map(CustomColor::label).collect();
        assert_eq!(labels, ["#111111", "#222222"], "custom");
        assert_eq!(theme.field().dots().len(), 1, "dots");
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
