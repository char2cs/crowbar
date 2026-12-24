mod clip_shape;
mod continuous_corner;
mod shader_corners;

pub(crate) use clip_shape::CORNERS;
pub use clip_shape::ClipShape;
pub use shader_corners::draw_continuous_corners;
