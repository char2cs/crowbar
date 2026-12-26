use crate::dialog::chooser::choice_kind::ChoiceKind;
use crate::dialog::chooser::file_filter::FileFilter;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct FileChoice {
    pub title: &'static str,
    pub kind: ChoiceKind,
    pub filter: Option<FileFilter>,
}
