use crate::Access;
use crate::document::Document;

const NOT_UTF8: &str = "Read-only: this file is not UTF-8 text";

impl Document {
    pub const fn seal(&mut self) {
        self.notice = Some(NOT_UTF8);
    }

    #[must_use]
    pub const fn notice(&self) -> Option<&'static str> {
        self.notice
    }

    pub(crate) const fn access(
        &self,
        asked: Access,
    ) -> Access {
        if self.notice.is_some() {
            return Access::ReadOnly;
        }
        asked
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::view::editor_view::test_support::{document_of, opened};

    #[gpui::test]
    fn a_sealed_document_is_read_only_says_why_and_takes_no_page_text(cx: &mut TestAppContext) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        let document = document_of(&view, window);
        document.update(window, |document, cx| {
            document.seal();
            document.take_page_text("b", cx);
        });
        let (access, notice, text) = document.read_with(window, |document, cx| {
            let access = document.access(Access::Editable);
            (access, document.notice(), document.text(cx))
        });
        assert_eq!(access, Access::ReadOnly);
        assert_eq!(notice, Some(NOT_UTF8));
        assert_eq!(text, "a");
    }
}
