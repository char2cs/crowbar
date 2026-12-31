mod color;
mod gradient;
mod paint;
#[cfg(test)]
mod test_support;
mod theme;

pub use color::color_dot::{ColorDot, DotKind, DotSet, Point};
pub use color::dot_color::dot_color;
pub use color::harmony::Harmony;
pub use color::rgb::{Rgb, Rgba, contrast_ratio, mix_linear, mix_oklab, readable_on_white, titles};
pub use color::tint::Tint;
pub use gradient::fill;
pub use paint::backdrop::{Backing, Conditions, Fill, Raster, Scheme, SidebarSide, Strength};
pub use paint::texture::{Error, Texture, TextureKind, Tile, Turn};
pub use theme::preset::{Preset, pages};
pub use theme::space_theme::SpaceTheme;
pub use theme::{ColorStep, PageTurn, ThemeEdit, Touch, last_page};
