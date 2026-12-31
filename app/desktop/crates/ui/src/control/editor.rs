pub(crate) mod document;
mod field;
#[cfg(test)]
mod test_support;
mod text_area;
mod text_input;

pub use field::{Keyboard, KeyboardNews, tell_when_done};
pub(crate) use text_area::bindings as text_area_bindings;
pub use text_area::{TextArea, TextAreaCondition, TextAreaSize};
pub use text_input::TextInput;
pub(crate) use text_input::bindings as text_input_bindings;
pub use text_input::text_input_event::TextInputEvent;
pub use text_input::view::text_input_style::TextInputStyle;
