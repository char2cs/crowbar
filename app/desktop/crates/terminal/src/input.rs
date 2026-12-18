mod clipboard;
use clipboard::dropped_paths;
use clipboard::paste;
use clipboard::paste_mode;
mod geometry;
mod keyboard;
mod modifiers;
mod pointer;
mod scroll;
use scroll::screen_buffer;
use scroll::scroll_accumulator;
use scroll::scrollbar_thumb;
use scroll::wheel_route;

pub use dropped_paths::format_dropped_paths;
pub use geometry::{CellHit, CellMetrics, CellSide, DragEdge, ViewPoint, cells_f32, floor_cells};
pub use keyboard::KeyInput;
pub(crate) use keyboard::{CursorKeys, encode_key};
pub use modifiers::Modifiers;
pub(crate) use paste::encode_paste;
pub(crate) use paste_mode::PasteMode;
pub use pointer::{
    ClickTracker, MouseAction, MouseButton, MouseEvent, MouseTracking, SelectionKind,
};
pub(crate) use pointer::{MouseEncoding, encode_mouse};
pub use screen_buffer::ScreenBuffer;
pub use scroll_accumulator::ScrollAccumulator;
pub use scrollbar_thumb::ScrollbarThumb;
pub use wheel_route::{WheelRoute, route_wheel};
