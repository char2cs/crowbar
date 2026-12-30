use gpui::SharedString;
use stage::Page;

#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub enum Spot {
    Level(u16),
    Thread,
    Code,
    Files,
}

impl Spot {
    #[must_use]
    pub fn page(self) -> Page {
        match self {
            Self::Level(_) => Page::Threads,
            Self::Thread => Page::Thread,
            Self::Code => Page::Code,
            Self::Files => Page::Files,
        }
    }

    pub(crate) fn id(
        self,
        part: &str,
    ) -> SharedString {
        let page = match self {
            Self::Level(level) => return format!("{part}-threads-{level}").into(),
            Self::Thread => "thread",
            Self::Code => "code",
            Self::Files => "files",
        };
        format!("{part}-{page}").into()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_spot_is_on_a_page_and_names_its_parts() {
        const CASES: [(Spot, Page, &str); 4] = [
            (Spot::Level(2), Page::Threads, "back-threads-2"),
            (Spot::Thread, Page::Thread, "back-thread"),
            (Spot::Code, Page::Code, "back-code"),
            (Spot::Files, Page::Files, "back-files"),
        ];
        for (spot, page, id) in CASES {
            assert_eq!(spot.page(), page);
            assert_eq!(&*spot.id("back"), id);
        }
    }
}
