use serde_json::json;

use crate::rgb::Rgba;
use crate::space_theme::SpaceTheme;

pub(crate) fn theme(
    dots: &[[u8; 3]],
    custom: &[&str],
    opacity: f64,
) -> SpaceTheme {
    let dots: Vec<_> = dots.iter().copied().map(stored_dot).collect();
    let stored = json!({"field": {"dots": dots}, "custom": custom, "opacity": opacity});
    serde_json::from_value(stored).expect("a stored theme")
}

fn stored_dot(color: [u8; 3]) -> serde_json::Value {
    json!({"at": {"x": 0.0, "y": 0.0}, "color": color})
}

pub(crate) fn near(
    color: Rgba,
    channels: [f64; 3],
    alpha: f64,
) -> bool {
    let off = color
        .channels()
        .into_iter()
        .zip(channels)
        .any(|(a, b)| (a - b).abs() > 0.01);
    !off && (color.alpha() - alpha).abs() < 0.001
}
