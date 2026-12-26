use crate::crowbar::extension::types::{ActionResult, FollowUp, NewThreadOpen};

fn follow_up(id: &str) -> Option<Option<FollowUp>> {
    match id {
        "none" => Some(None),
        "open-ide-tab" => Some(Some(FollowUp::OpenIdeTab((
            "diff".into(),
            vec![("a".into(), "b".into())],
        )))),
        "open-thread" => Some(Some(FollowUp::OpenThread("t".into()))),
        "enter-folder" => Some(Some(FollowUp::EnterFolder("f".into()))),
        "reveal-folder" => Some(Some(FollowUp::RevealFolder("f".into()))),
        "show-panel" => Some(Some(FollowUp::ShowPanel("p".into()))),
        "open-new-thread" => Some(Some(FollowUp::OpenNewThread(NewThreadOpen {
            parent: "pk".into(),
            mode: "m".into(),
        }))),
        "attach" => Some(Some(FollowUp::Attach(("a".into(), "b".into())))),
        _ => None,
    }
}

pub fn for_id(id: &str) -> Option<ActionResult> {
    follow_up(id).map(|then| ActionResult {
        value: "{\"ok\":true}".into(),
        then,
    })
}
