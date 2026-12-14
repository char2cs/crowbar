use protocol::Params;

use crate::error::Result;
use crate::panes::kinds::core_panes::{FOLDER_ID, THREAD_ID};

const VIEW: &str = "view";

pub(crate) fn folder_view(
    folder: &str,
    view: &str,
) -> Result<Params> {
    Ok(Params::default()
        .with(FOLDER_ID, folder)?
        .with(VIEW, view)?)
}

pub(crate) fn thread_view(
    thread: &str,
    view: &str,
) -> Result<Params> {
    Ok(Params::default()
        .with(THREAD_ID, thread)?
        .with(VIEW, view)?)
}

pub(crate) fn marks_view(params: &Params) -> bool {
    params.get(VIEW).is_some()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_view_names_the_folder_or_thread_it_shows_and_is_marked_as_a_view() {
        let folder = folder_view("f1", "board").unwrap();
        let thread = thread_view("t1", "run").unwrap();
        assert_eq!(folder.get("folderId"), Some("f1"));
        assert_eq!(folder.get("threadId"), None);
        assert_eq!(thread.get("threadId"), Some("t1"));
        assert!(marks_view(&folder) && marks_view(&thread));
        let chat = Params::default().with("threadId", "t1").unwrap();
        assert!(!marks_view(&chat), "a chat is no view");
    }
}
