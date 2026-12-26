use panehost::{EXTENSION_PARAM, ExtensionView, VIEW_PARAM};
use protocol::Params;

use crate::error::Result;
use crate::panes::surface::kinds::core::core_panes::{FOLDER_ID, THREAD_ID};

pub(crate) fn folder_view(
    folder: &str,
    view: &ExtensionView,
) -> Result<Params> {
    marked(Params::default().with(FOLDER_ID, folder)?, view)
}

pub(crate) fn thread_view(
    thread: &str,
    view: &ExtensionView,
) -> Result<Params> {
    marked(Params::default().with(THREAD_ID, thread)?, view)
}

fn marked(
    params: Params,
    view: &ExtensionView,
) -> Result<Params> {
    Ok(params
        .with(EXTENSION_PARAM, view.extension.as_str())?
        .with(VIEW_PARAM, &view.id)?)
}

pub(crate) fn marks_view(params: &Params) -> bool {
    params.get(VIEW_PARAM).is_some()
}

pub(crate) fn owner_of(params: &Params) -> Option<&str> {
    params.get(EXTENSION_PARAM)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_view_names_the_folder_or_thread_it_shows_and_is_marked_as_a_view() {
        let view = |id: &str| ExtensionView {
            extension: protocol::ExtensionId::new("dw").unwrap(),
            id: id.to_owned(),
            entry: String::new(),
            scope: panehost::ViewScope::Folder,
        };
        let folder = folder_view("f1", &view("board")).unwrap();
        let thread = thread_view("t1", &view("run")).unwrap();
        assert_eq!(owner_of(&folder), Some("dw"));
        assert_eq!(folder.get("view"), Some("board"));
        assert_eq!(folder.get("folderId"), Some("f1"));
        assert_eq!(folder.get("threadId"), None);
        assert_eq!(thread.get("threadId"), Some("t1"));
        assert!(marks_view(&folder) && marks_view(&thread));
        let chat = Params::default().with("threadId", "t1").unwrap();
        assert!(!marks_view(&chat), "a chat is no view");
    }
}
