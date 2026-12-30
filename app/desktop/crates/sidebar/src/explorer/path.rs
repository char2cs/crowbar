mod file_filter;
pub(in crate::explorer) mod file_key;
mod file_match;
mod file_steps;
mod folder_chain;
mod hidden_pattern;
mod shifts;

pub use file_key::FileKey;
pub use file_match::{highlighted_name, matching_files};
