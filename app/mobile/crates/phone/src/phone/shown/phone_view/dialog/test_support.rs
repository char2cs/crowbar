use gpui::{TestAppContext, px};
use store::extensions::{ModalDecl, ModalOpening};

use crate::phone::route::Route;
use crate::phone::shown::test_support::opened::{Opened, open};

pub(crate) const ROW: &str = "row inv folder";
pub(crate) const REGISTER: &str =
    r#"{"sdk":1,"kind":"pane.register","typeId":"ext.git.discard","sdkVersion":"1.0"}"#;
const ASKS_FIRST: &str = r#"{"sdk":1,"kind":"modal.onDismissRequest"}"#;
pub(crate) const RESTS: &str = r#"{"sdk":1,"kind":"modal.setBusy","busy":false}"#;
pub(crate) const WORKS: &str = r#"{"sdk":1,"kind":"modal.setBusy","busy":true}"#;
pub(crate) const DONE: &str =
    r#"{"sdk":1,"kind":"modal.close","result":{"value":{"branch":true},"then":{"thread":"chat"}}}"#;

fn discard() -> ModalOpening {
    ModalOpening {
        host_id: "local".to_owned(),
        host: Some("Studio".to_owned()),
        extension: "git".to_owned(),
        extension_name: "Git".to_owned(),
        action: "git.discard".to_owned(),
        modal: ModalDecl {
            id: "discard".to_owned(),
            title: "Discard changes".to_owned(),
            entry: "ui/discard.html".to_owned(),
            size: "small".to_owned(),
            params: Vec::new(),
        },
        on_close: Some("git.discarded".to_owned()),
        when: None,
        params: vec![("folder".to_owned(), "folder".to_owned())],
        space: Some("inv".to_owned()),
    }
}

pub(crate) fn asked(cx: &mut TestAppContext) -> Opened {
    let mut opened = open(cx, (Route::default(), px(402.0)));
    opened.press_part("row inv demo");
    opened.desk.dialog.replace(Some(discard()));
    opened.change();
    opened.pick(ROW, "Discard…");
    opened.settle();
    opened
}

pub(crate) fn has(
    opened: &mut Opened,
    part: &str,
) -> bool {
    opened.settle();
    opened.find_part(part).is_some()
}

pub(crate) fn is_open(opened: &mut Opened) -> bool {
    has(opened, "dialog-cancel")
}

pub(crate) fn asking(cx: &mut TestAppContext) -> Opened {
    let opened = asked(cx);
    for frame in [REGISTER, ASKS_FIRST] {
        opened.web.say(frame);
    }
    opened
}
