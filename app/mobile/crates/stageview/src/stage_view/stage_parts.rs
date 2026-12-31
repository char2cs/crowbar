use std::rc::Rc;

use stage::Page;

use crate::rail::rail_faces::RailFaces;
use crate::stage_view::moves::safe_area::SafeArea;

pub struct StageParts {
    pub page: Page,
    pub level: u16,
    pub faces: Rc<dyn RailFaces>,
    pub safe_area: SafeArea,
}

impl std::fmt::Debug for StageParts {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("StageParts")
            .field("page", &self.page)
            .field("level", &self.level)
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use gpui::Edges;

    use super::*;
    use crate::test_support::faces::Faces;

    #[test]
    fn they_tell_where_the_stage_stands() {
        let parts = StageParts {
            page: Page::Code,
            level: 2,
            faces: Rc::new(Faces::default()),
            safe_area: Rc::new(|_| Edges::default()),
        };
        let told = format!("{parts:?}");
        assert_eq!(told, "StageParts { page: Code, level: 2, .. }");
    }
}
