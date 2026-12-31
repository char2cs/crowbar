pub(crate) mod level_place;
pub(crate) mod page_place;

use crate::page::Page;
use crate::scene::level_place::LevelPlace;
use crate::scene::page_place::PagePlace;

#[derive(Debug, Clone, PartialEq)]
pub struct Scene {
    pub pages: [PagePlace; Page::COUNT],
    pub levels: Vec<LevelPlace>,
    pub push: f32,
    pub shift: f32,
}

impl Scene {
    pub fn visible(&self) -> impl Iterator<Item = &PagePlace> {
        self.pages.iter().filter(|place| place.visible)
    }

    #[must_use]
    pub fn page_at(
        &self,
        x: f32,
    ) -> Option<Page> {
        self.visible()
            .filter(|place| (place.x..place.x + place.width).contains(&x))
            .last()
            .map(|place| place.page)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::page::sides::Sides;

    fn standing(
        page: Page,
        x: f32,
    ) -> PagePlace {
        let (width, visible, shade) = (300.0, true, 0.0);
        PagePlace {
            page,
            x,
            width,
            sides: Sides::default(),
            visible,
            shade,
        }
    }

    #[test]
    fn a_finger_is_on_the_topmost_page_that_can_be_seen() {
        let mut files = standing(Page::Files, 100.0);
        files.visible = false;
        let [threads, thread] =
            [(Page::Threads, 0.0), (Page::Thread, 200.0)].map(|(page, x)| standing(page, x));
        let scene = Scene {
            pages: [threads, thread, files, standing(Page::Code, 900.0)],
            levels: Vec::new(),
            push: 0.0,
            shift: 0.0,
        };
        let cases = [
            (150.0, Some(Page::Threads)),
            (250.0, Some(Page::Thread)),
            (499.0, Some(Page::Thread)),
            (600.0, None),
        ];
        for (x, page) in cases {
            assert_eq!(scene.page_at(x), page, "at {x}");
        }
    }
}
