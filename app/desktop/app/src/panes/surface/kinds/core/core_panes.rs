use layout::{FOLDER_ID, THREAD_ID};
use panehost::chat_params;
use protocol::{PaneTypeId, Params};
use store::footer::Mode;

use crate::error::Result;

pub(crate) const CHAT: &str = PaneTypeId::CHAT;
pub(crate) const AWAITING: &str = "awaiting";
const PARENT_THREAD_ID: &str = "parentThreadId";
const MODE: &str = "mode";
const SPACE_ID: &str = "spaceId";
const IMPORT: &str = "import";
pub(crate) const BROWSER: &str = browser::BROWSER_PANE_TYPE;

pub(crate) fn draft_params(draft: &store::DraftThread) -> Result<Params> {
    let params = chat_params(&draft.id)?.with(MODE, draft.mode.as_str())?;
    let params = with_set(params, (SPACE_ID, &draft.space))?;
    let params = with_set(params, (FOLDER_ID, &draft.folder))?;
    with_set(params, (PARENT_THREAD_ID, &draft.parent))
}

pub(crate) fn awaiting_first_message(params: Params) -> Result<Params> {
    Ok(params.with(AWAITING, "first-message")?)
}

pub(crate) fn draft_of(
    space: &str,
    params: &Params,
) -> Option<store::DraftThread> {
    let read = |key| params.get(key).unwrap_or_default().to_owned();
    let mode = match params.get(MODE) {
        Some(IMPORT) => Mode::Import,
        _ => Mode::New,
    };
    Some(store::DraftThread {
        id: params.get(THREAD_ID)?.to_owned(),
        space: space.to_owned(),
        folder: read(FOLDER_ID),
        parent: read(PARENT_THREAD_ID),
        mode,
    })
}

fn with_set(
    params: Params,
    (key, value): (&str, &str),
) -> Result<Params> {
    if value.is_empty() {
        return Ok(params);
    }
    Ok(params.with(key, value)?)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_draft_names_its_folder_parent_thread_and_mode_and_leaves_out_what_it_has_not() {
        let draft = store::DraftThread {
            id: "draft-u1".into(),
            space: "p".into(),
            folder: "f".into(),
            parent: String::new(),
            mode: Mode::Import,
        };
        let params = draft_params(&draft).unwrap();
        let read = |key| params.get(key);
        assert_eq!(
            [
                read("threadId"),
                read("folderId"),
                read("mode"),
                read("spaceId")
            ],
            [Some("draft-u1"), Some("f"), Some("import"), Some("p")]
        );
        assert_eq!(read("parentThreadId"), None, "the home has no parent row");
        assert_eq!(read("workspaceId"), None, "no workspace is named");
        assert_eq!(draft_of("p", &params), Some(draft), "read back whole");
    }
}
