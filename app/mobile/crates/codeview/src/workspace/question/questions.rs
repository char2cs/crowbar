use std::collections::BTreeMap;

use crate::workspace::file::carried::upload::Upload;
use crate::workspace::question::inquiry::Inquiry;

const NAME: &str = "code-question";

#[derive(Debug, Default)]
pub(crate) struct Questions {
    open: BTreeMap<String, Inquiry>,
    asked: u64,
}

impl Questions {
    pub(crate) fn next_id(&mut self) -> String {
        self.asked += 1;
        format!("{NAME}-{}", self.asked)
    }

    pub(crate) fn wait_for(
        &mut self,
        id: String,
        inquiry: Inquiry,
    ) {
        self.open.insert(id, inquiry);
    }

    pub(crate) fn take(
        &mut self,
        id: &str,
    ) -> Option<Inquiry> {
        self.open.remove(id)
    }

    pub(crate) fn upload(&mut self) -> Option<(&String, &mut Upload)> {
        self.open
            .iter_mut()
            .find_map(|(id, inquiry)| match inquiry {
                Inquiry::Upload(upload) => Some((id, upload)),
                _ => None,
            })
    }

    pub(crate) fn offers_edits(&self) -> bool {
        self.open.values().any(is_edit)
    }

    pub(crate) fn forget_edits(&mut self) {
        self.open.retain(|_, inquiry| !is_edit(inquiry));
    }
}

const fn is_edit(inquiry: &Inquiry) -> bool {
    matches!(inquiry, Inquiry::EditFile { .. })
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    #[test]
    fn a_question_is_answered_once_and_only_by_its_own_name() {
        let mut questions = Questions::default();
        let pane = PaneId::new("p1").unwrap();
        let (first, second) = (questions.next_id(), questions.next_id());
        questions.wait_for(first.clone(), Inquiry::Unsaved(pane));
        assert!(questions.take(&second).is_none(), "another one");
        assert!(questions.take(&first).is_some());
        assert!(questions.take(&first).is_none(), "answered already");
    }
}
