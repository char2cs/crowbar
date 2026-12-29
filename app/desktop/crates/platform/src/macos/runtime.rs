mod main_thread;
mod method_swap;
pub(crate) mod process_exit;

pub use main_thread::on_main_thread;
pub(crate) use method_swap::{replace, untyped};
