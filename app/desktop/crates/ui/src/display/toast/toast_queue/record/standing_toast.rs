use gpui::SharedString;

use crate::display::toast::toast_kind::ToastKind;
use crate::display::toast::toast_queue::ToastQueue;
use crate::display::toast::toast_queue::record::entry::Entry;
use crate::display::toast::toast_queue::record::toast_id::ToastId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct StandingToast {
    pub id: ToastId,
    pub key: Option<SharedString>,
    pub kind: ToastKind,
    pub title: Option<SharedString>,
    pub message: SharedString,
}

impl From<&Entry> for StandingToast {
    fn from(entry: &Entry) -> Self {
        Self {
            id: entry.id,
            key: entry.key.clone(),
            kind: entry.kind,
            title: entry.title.clone(),
            message: entry.message.clone(),
        }
    }
}

impl ToastQueue {
    pub fn standing(&self) -> impl Iterator<Item = StandingToast> {
        let standing = self.entries.iter().filter(|entry| !entry.leaving);
        standing.map(StandingToast::from)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::display::toast::test_support::{push, queue};
    use crate::display::toast::toast_queue::{ToastContent, ToastLifetime};

    #[gpui::test]
    fn what_stands_is_read_newest_first_without_what_leaves(cx: &mut TestAppContext) {
        let queue = queue(cx);
        let kept = push(&queue, ToastLifetime::Pinned, cx);
        let gone = push(&queue, ToastLifetime::Pinned, cx);
        let content = ToastContent::new(ToastKind::Error, "down").titled("Push failed");
        let newest = queue.update(cx, |queue, cx| {
            queue.dismiss(gone, cx);
            queue.show("push", (content, ToastLifetime::Pinned), cx)
        });
        let standing: Vec<_> = queue.read_with(cx, |queue, _| queue.standing().collect());
        let first = StandingToast {
            id: newest,
            key: Some("push".into()),
            kind: ToastKind::Error,
            title: Some("Push failed".into()),
            message: "down".into(),
        };
        assert_eq!(standing.first(), Some(&first));
        assert_eq!(standing.last().map(|toast| toast.id), Some(kept));
        assert_eq!(standing.len(), 2);
    }
}
