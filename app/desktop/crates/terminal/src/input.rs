mod clipboard;
mod geometry;
mod keyboard;
mod modifiers;
mod pointer;
mod scroll;

pub use clipboard::dropped_paths::format_dropped_paths;
pub use geometry::{CellHit, CellMetrics, CellSide, DragEdge, ViewPoint, cells_f32, floor_cells};
pub use keyboard::KeyInput;
pub(crate) use keyboard::{CursorKeys, encode_key};
pub use modifiers::Modifiers;
pub(crate) use clipboard::paste::encode_paste;
pub(crate) use clipboard::paste_mode::PasteMode;
pub use pointer::{
    ClickTracker, MouseAction, MouseButton, MouseEvent, MouseTracking, SelectionKind,
};
pub(crate) use pointer::{MouseEncoding, encode_mouse};
pub use scroll::screen_buffer::ScreenBuffer;
pub use scroll::scroll_accumulator::ScrollAccumulator;
pub use scroll::scrollbar_thumb::ScrollbarThumb;
pub use scroll::wheel_route::{WheelRoute, route_wheel};
